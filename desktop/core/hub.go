package core

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type node struct {
	*wire
	registration
	done chan struct{}
	mu   sync.Mutex
	jobs map[id]chan frame
}
type Hub struct {
	token string
	nodes sync.Map
}

func New(token string) *Hub { return &Hub{token: token} }
func (h *Hub) Close()       { h.nodes.Range(func(_, v any) bool { v.(*node).Close(); return true }) }
func (h *Hub) attach(r http.ResponseWriter, q *http.Request) {
	if h.token == "" || subtle.ConstantTimeCompare([]byte(q.Header.Get("Authorization")), []byte("Bearer "+h.token)) != 1 {
		fail(r, 401, "Invalid node token")
		return
	}
	up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
	c, e := up.Upgrade(r, q, nil)
	if e != nil {
		return
	}
	n := &node{wire: wrap(c), jobs: make(map[id]chan frame), done: make(chan struct{})}
	defer n.Close()
	defer close(n.done)
	f, e := n.read()
	if e != nil || f.kind != reg || json.Unmarshal(f.data, &n.registration) != nil || len(n.Key) != 64 || n.Model == "" {
		return
	}
	if _, exists := h.nodes.LoadOrStore(n.Key, n); exists {
		return
	}
	defer h.nodes.Delete(n.Key)
	n.send(ack, zero, encode(map[string]string{"node_id": Secret()}))
	for {
		f, e = n.read()
		if e != nil {
			return
		}
		if f.kind == ping {
			n.send(ping, zero, nil)
			continue
		}
		n.mu.Lock()
		ch := n.jobs[f.id]
		n.mu.Unlock()
		if ch != nil {
			select {
			case ch <- f:
			case <-time.After(5 * time.Second):
				return
			}
		}
	}
}
func (h *Hub) ServeHTTP(r http.ResponseWriter, q *http.Request) {
	if q.URL.Path == "/ws/node" {
		h.attach(r, q)
		return
	}
	key, ok := strings.CutPrefix(q.Header.Get("Authorization"), "Bearer ")
	v, found := h.nodes.Load(digest(key))
	if !ok || !found {
		fail(r, 401, "Invalid key or offline")
		return
	}
	n := v.(*node)
	if q.Method == "GET" && q.URL.Path == "/v1/models" {
		reply(r, 200, map[string]any{"object": "list", "data": []any{map[string]string{"id": n.Model, "object": "model", "owned_by": "ShareLLM"}}})
		return
	}
	if q.Method != "POST" || q.URL.Path != "/v1/chat/completions" {
		fail(r, 404, "Unknown endpoint")
		return
	}
	b, e := io.ReadAll(http.MaxBytesReader(r, q.Body, limit))
	if e != nil {
		fail(r, 413, "Body limit 1 MiB")
		return
	}
	stream, ok := valid(b, n.Model)
	if !ok {
		fail(r, 400, "Check model and messages")
		return
	}
	var i id
	rand.Read(i[:])
	ch := make(chan frame, 64)
	n.mu.Lock()
	if len(n.jobs) >= 2 {
		n.mu.Unlock()
		fail(r, 429, "Node busy")
		return
	}
	n.jobs[i] = ch
	n.mu.Unlock()
	finished := false
	defer func() {
		n.mu.Lock()
		delete(n.jobs, i)
		n.mu.Unlock()
		if !finished {
			n.send(cancel, i, nil)
		}
	}()
	if n.send(start, i, b) != nil {
		fail(r, 503, "Offline")
		return
	}
	timer := time.NewTimer(180 * time.Second)
	defer timer.Stop()
	sent := false
	abort := func(msg string) {
		if sent {
			panic(http.ErrAbortHandler)
		}
		fail(r, 502, msg)
	}
	for {
		select {
		case <-q.Context().Done():
			return
		case <-n.done:
			abort("Node disconnected")
			return
		case <-timer.C:
			abort("Inference timeout")
			return
		case f := <-ch:
			timer.Reset(180 * time.Second)
			switch f.kind {
			case chunk:
				if !sent {
					r.Header().Set("Content-Type", "application/json")
					if stream {
						r.Header().Set("Content-Type", "text/event-stream")
						r.Header().Set("X-Accel-Buffering", "no")
					}
					sent = true
				}
				rc := http.NewResponseController(r)
				rc.SetWriteDeadline(time.Now().Add(30 * time.Second))
				if _, e = r.Write(f.data); e != nil {
					return
				}
				if stream {
					if rc.Flush() != nil {
						return
					}
				}
				rc.SetWriteDeadline(time.Time{})
			case end:
				finished = true
				return
			case failure:
				finished = true
				abort(string(f.data))
				return
			}
		}
	}
}
func Server(h *Hub) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
}
