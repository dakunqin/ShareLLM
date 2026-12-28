package core

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestShare(t *testing.T) {
	local := os.Getenv("TEST_OLLAMA")
	external := os.Getenv("TEST_GATEWAY")
	model := "lfm3-omni:latest"
	cancelled := make(chan bool, 2)
	if local == "" {
		mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			io.WriteString(w, "data: hello\n\n")
			w.(http.Flusher).Flush()
			if strings.Contains(string(b), "hold") {
				<-r.Context().Done()
				cancelled <- true
				return
			}
			io.WriteString(w, "data: [DONE]\n\n")
		}))
		defer mock.Close()
		local = mock.URL
	} else {
		names, e := Models(local)
		if e != nil {
			t.Fatal(e)
		}
		t.Log(len(names), "models")
	}
	hub := New("token")
	if external == "" {
		s := httptest.NewServer(hub)
		defer s.Close()
		external = s.URL
	}
	ready := make(chan bool, 4)
	a := Agent{local, "ws" + external[4:] + "/ws/node", "token", model, Secret(), func(s string) {
		if s == "分享中" {
			ready <- true
		}
	}}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go a.Run(ctx)
	wait := func() {
		select {
		case <-ready:
		case <-time.After(8 * time.Second):
			t.Fatal("not registered")
		}
	}
	wait()
	call := func(ctx context.Context, key, name, msg string, code int) *http.Response {
		q, _ := http.NewRequestWithContext(ctx, "POST", external+"/v1/chat/completions", strings.NewReader(`{"stream":true,"model":"`+name+`","messages":[{"role":"user","content":"`+msg+`"}]}`))
		q.Header.Set("Authorization", "Bearer "+key)
		r, e := http.DefaultClient.Do(q)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { r.Body.Close() })
		if r.StatusCode != code {
			b, _ := io.ReadAll(r.Body)
			t.Fatal(r.StatusCode, string(b))
		}
		return r
	}
	call(ctx, "wrong", model, "hi", 401)
	call(ctx, a.Key, "wrong", "hi", 400)
	if os.Getenv("TEST_OLLAMA") == "" {
		hold, cancelHold := context.WithCancel(ctx)
		defer cancelHold()
		call(hold, a.Key, model, "hold", 200)
		call(hold, a.Key, model, "hold", 200)
		call(ctx, a.Key, model, "busy", 429)
		cancelHold()
		for range 2 {
			select {
			case <-cancelled:
			case <-time.After(3 * time.Second):
				t.Fatal("missing cancellation")
			}
		}
		hub.Close()
		wait()
	}
	r := call(ctx, a.Key, model, "只回复你好", 200)
	b, e := io.ReadAll(r.Body)
	if e != nil || !strings.Contains(string(b), "[DONE]") {
		t.Fatal(e, string(b))
	}
	t.Log(len(b), "bytes")
	stop()
	time.Sleep(200 * time.Millisecond)
	call(context.Background(), a.Key, model, "hi", 401)
}
