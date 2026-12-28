package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"net"
	"net/http"
	"net/url"
	"os"
	"sharellm/core"
	"slices"
	"strings"
	"sync"
)

//go:embed all:ui
var assets embed.FS

const local = "http://127.0.0.1:11434"

type State struct{ Status, Key, Base, Model string }
type App struct {
	mu           sync.Mutex
	ctx          context.Context
	state        State
	cancel, chat context.CancelFunc
	hub          *core.Hub
	srv          *http.Server
	seq          int
}

func (a *App) Models() ([]string, error) { return core.Models(local) }
func (a *App) Addresses() []string {
	out := []string{}
	addrs, _ := net.InterfaceAddrs()
	for _, v := range addrs {
		ip, _, _ := net.ParseCIDR(v.String())
		if ip.To4() != nil && ip.IsPrivate() {
			out = append(out, ip.String())
		}
	}
	return out
}
func (a *App) State() State { a.mu.Lock(); defer a.mu.Unlock(); return a.state }
func (a *App) Start(model, mode, addr, token string) error {
	names, e := a.Models()
	if e != nil {
		return e
	}
	if !slices.Contains(names, model) {
		return errors.New("请选择本地模型")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return errors.New("请先停止分享")
	}
	if mode == "remote" {
		addr = strings.TrimRight(addr, "/")
		u, e := url.Parse(addr)
		if e != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || token == "" || !(u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) {
			return errors.New("请填写 HTTPS 网关根地址及节点令牌")
		}
	} else {
		host := "127.0.0.1"
		if mode == "lan" {
			if !slices.Contains(a.Addresses(), addr) {
				return errors.New("请选择局域网网卡")
			}
			host = addr
		}
		l, e := net.Listen("tcp4", host+":17891")
		if e != nil {
			return e
		}
		addr = "http://" + l.Addr().String()
		token = core.Secret()
		a.hub = core.New(token)
		a.srv = core.Server(a.hub)
		go a.srv.Serve(l)
	}
	ctx, stop := context.WithCancel(a.ctx)
	a.cancel = stop
	a.state = State{"连接中", "sk-share-" + core.Secret(), addr + "/v1", model}
	agent := core.Agent{Local: local, URL: "ws" + addr[4:] + "/ws/node", Token: token, Key: a.state.Key, Model: model, Status: func(s string) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if ctx.Err() == nil {
			a.state.Status = s
		}
	}}
	go agent.Run(ctx)
	return nil
}
func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.chat != nil {
		a.chat()
		a.chat = nil
	}
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.srv != nil {
		a.srv.Close()
		a.hub.Close()
		a.srv = nil
	}
	a.state = State{Status: "未分享"}
}
func (a *App) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.chat != nil {
		a.chat()
	}
}
func (a *App) Test(prompt string) error {
	a.mu.Lock()
	s := a.state
	if s.Status != "分享中" || a.chat != nil {
		a.mu.Unlock()
		return errors.New("节点未就绪")
	}
	ctx, done := context.WithCancel(a.ctx)
	a.chat = done
	a.seq++
	seq := a.seq
	a.mu.Unlock()
	defer func() {
		done()
		a.mu.Lock()
		if seq == a.seq {
			a.chat = nil
		}
		a.mu.Unlock()
	}()
	b, _ := json.Marshal(map[string]any{"model": s.Model, "stream": true, "messages": []any{map[string]string{"role": "user", "content": prompt}}})
	req, e := http.NewRequestWithContext(ctx, "POST", s.Base+"/chat/completions", bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+s.Key)
	req.Header.Set("Content-Type", "application/json")
	r, e := http.DefaultClient.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("网关返回 %d，请检查 Ollama 模型及可用内存", r.StatusCode)
	}
	sc := bufio.NewScanner(r.Body)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		if strings.TrimSpace(line) == "[DONE]" {
			return nil
		}
		var m struct {
			Choices []struct{ Delta struct{ Content string } }
		}
		if json.Unmarshal([]byte(line), &m) == nil && len(m.Choices) > 0 && m.Choices[0].Delta.Content != "" {
			runtime.EventsEmit(a.ctx, "answer", m.Choices[0].Delta.Content)
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return errors.New("响应提前结束")
}
func (a *App) Ready() {
	if len(os.Args) == 2 && os.Args[1] == "--smoke-test" {
		runtime.Quit(a.ctx)
	}
}
func main() {
	a := &App{state: State{Status: "未分享"}}
	err := wails.Run(&options.App{Title: "ShareLLM  ·  私密分享", Width: 1030, Height: 785, MinWidth: 840, MinHeight: 680, AssetServer: &assetserver.Options{Assets: assets}, OnStartup: func(ctx context.Context) { a.ctx = ctx }, OnShutdown: func(context.Context) { a.Stop() }, Bind: []interface{}{a}})
	if err != nil {
		panic(err)
	}
}
