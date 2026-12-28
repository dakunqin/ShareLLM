package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Agent struct {
	Local, URL, Token, Model, Key string
	Status                        func(string)
}

func Models(local string) ([]string, error) {
	c := http.Client{Timeout: 12 * time.Second}
	r, e := c.Get(local + "/api/tags")
	if e != nil {
		return nil, errors.New("请先启动 Ollama，再点击刷新")
	}
	defer r.Body.Close()
	var data struct {
		Models []struct {
			Name   string
			Remote string `json:"remote_host"`
		}
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&data) != nil {
		return nil, errors.New("读取 Ollama 模型列表失败")
	}
	out := []string{}
	for _, m := range data.Models {
		if m.Remote == "" && !strings.HasSuffix(m.Name, ":cloud") {
			out = append(out, m.Name)
		}
	}
	return out, nil
}
func (a Agent) Run(ctx context.Context) {
	for ctx.Err() == nil {
		a.Status("连接中")
		err := a.connect(ctx)
		if ctx.Err() != nil {
			return
		}
		msg := "连接中断，3 秒后重试"
		if err != nil {
			msg = err.Error()
		}
		a.Status(msg)
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
func (a Agent) connect(parent context.Context) error {
	ctx, stop := context.WithCancel(parent)
	defer stop()
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	c, r, e := d.DialContext(ctx, a.URL, http.Header{"Authorization": {"Bearer " + a.Token}})
	if e != nil {
		if r != nil && r.StatusCode == 401 {
			return errors.New("节点令牌无效，请停止并重新填写")
		}
		return errors.New("无法连接网关，正在重试")
	}
	w := wrap(c)
	defer w.Close()
	context.AfterFunc(ctx, func() { w.Close() })
	w.send(reg, zero, encode(registration{digest(a.Key), a.Model}))
	f, e := w.read()
	if e != nil || f.kind != ack {
		return nil
	}
	a.Status("分享中")
	var jobs sync.Map
	slots := make(chan struct{}, 2)
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if w.send(ping, zero, encode(map[string]int{"active": len(slots)})) != nil {
					return
				}
			}
		}
	}()
	for {
		f, e := w.read()
		if e != nil {
			return nil
		}
		switch f.kind {
		case cancel:
			if v, ok := jobs.Load(f.id); ok {
				v.(context.CancelFunc)()
			}
		case start:
			if _, ok := valid(f.data, a.Model); !ok {
				w.send(failure, f.id, []byte("Invalid model"))
				continue
			}
			select {
			case slots <- struct{}{}:
			default:
				w.send(failure, f.id, []byte("Busy"))
				continue
			}
			job, done := context.WithCancel(ctx)
			jobs.Store(f.id, done)
			go func() {
				defer done()
				defer jobs.Delete(f.id)
				defer func() { <-slots }()
				err := a.forward(job, w, f)
				if job.Err() != nil {
					return
				}
				if err != nil {
					w.send(failure, f.id, encode(map[string]any{"code": 5002, "message": err.Error()}))
				} else {
					w.send(end, f.id, []byte("{}"))
				}
			}()
		}
	}
}
func (a Agent) forward(ctx context.Context, w *wire, f frame) error {
	req, e := http.NewRequestWithContext(ctx, "POST", a.Local+"/v1/chat/completions", bytes.NewReader(f.data))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	r, e := http.DefaultClient.Do(req)
	if e != nil {
		return errors.New("Ollama connection failed")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Ollama HTTP %d", r.StatusCode)
	}
	buf := make([]byte, 32768)
	for {
		n, e := r.Body.Read(buf)
		if n > 0 {
			if err := w.send(chunk, f.id, buf[:n]); err != nil {
				return err
			}
		}
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return errors.New("Ollama stream interrupted")
		}
	}
}
