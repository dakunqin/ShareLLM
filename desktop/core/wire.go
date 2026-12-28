package core

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type id [16]byte

var zero id

const (
	reg     = 1
	ack     = 2
	ping    = 3
	start   = 16
	chunk   = 17
	end     = 18
	cancel  = 19
	failure = 255
	limit   = 1 << 20
)

type frame struct {
	kind byte
	id   id
	data []byte
}
type wire struct {
	*websocket.Conn
	mu sync.Mutex
}

func wrap(c *websocket.Conn) *wire { c.SetReadLimit(limit + 21); return &wire{Conn: c} }
func (w *wire) send(k byte, i id, b []byte) error {
	buf := make([]byte, 21+len(b))
	buf[0] = k
	copy(buf[1:], i[:])
	binary.BigEndian.PutUint32(buf[17:], uint32(len(b)))
	copy(buf[21:], b)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.SetWriteDeadline(time.Now().Add(8 * time.Second))
	err := w.WriteMessage(websocket.BinaryMessage, buf)
	if err != nil {
		w.Close()
	}
	return err
}
func (w *wire) read() (frame, error) {
	w.SetReadDeadline(time.Now().Add(25 * time.Second))
	t, b, e := w.ReadMessage()
	if e != nil {
		return frame{}, e
	}
	if t != 2 || len(b) < 21 || int(binary.BigEndian.Uint32(b[17:])) != len(b)-21 {
		return frame{}, errors.New("invalid frame")
	}
	return frame{b[0], id(b[1:17]), b[21:]}, nil
}
func Secret() string         { return rand.Text() }
func digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func encode(v any) []byte    { b, _ := json.Marshal(v); return b }

type registration struct{ Key, Model string }
type request struct {
	Model    string
	Messages []json.RawMessage
	Stream   bool
}

func valid(b []byte, model string) (bool, bool) {
	var q request
	if json.Unmarshal(b, &q) != nil || q.Model != model || len(q.Messages) == 0 {
		return false, false
	}
	return q.Stream, true
}
func reply(r http.ResponseWriter, status int, v any) {
	r.Header().Set("Content-Type", "application/json")
	r.WriteHeader(status)
	r.Write(encode(v))
}
func fail(r http.ResponseWriter, status int, msg string) {
	reply(r, status, map[string]any{"error": map[string]any{"message": msg, "code": status}})
}
