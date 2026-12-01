package main

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rclone/rclone/fs"
)

// Error is a failure with a code the UI can switch on (docs/protocol.md, section 6).
type Error struct{ Code, Message string }

func (e *Error) Error() string { return e.Message }

// Handler answers one request; req is the whole request line.
type Handler func(req json.RawMessage) (any, error)

// Server is the UI link of docs/protocol.md, section 1: one JSON object per line over loopback TCP.
type Server struct {
	dir      string
	hello    func() any
	token    string
	ln       net.Listener
	handlers map[string]Handler
	async    map[string]bool // the cmds in handlers that run beside the connection's reader

	mu      sync.Mutex
	clients map[*client]bool
	closed  bool
	wg      sync.WaitGroup

	OnIdle func() // called when the last client has gone (not at Close); set before Serve
}

type client struct {
	conn   net.Conn
	out    chan []byte
	done   chan struct{}
	once   sync.Once
	authed atomic.Bool
}

func (c *client) close() {
	c.once.Do(func() {
		close(c.done)
		c.conn.Close()
	})
}

// NewServer listens on an ephemeral loopback port and publishes port and token in
// dataDir/engine.json. TCP, not a Unix socket: a process killed while binding a named Unix
// socket breaks the phone's network stack until a reboot (base-bb10, docs/02-architecture.md).
func NewServer(dataDir string, hello func() any) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	tok := make([]byte, 16)
	if _, err := rand.Read(tok); err != nil {
		ln.Close()
		return nil, err
	}
	s := &Server{dir: dataDir, hello: hello, token: hex.EncodeToString(tok), ln: ln,
		handlers: map[string]Handler{}, async: map[string]bool{}, clients: map[*client]bool{}}
	info, _ := json.Marshal(map[string]any{"port": ln.Addr().(*net.TCPAddr).Port, "token": s.token})
	if err := writeFileAtomic(filepath.Join(dataDir, "engine.json"), info); err != nil {
		ln.Close()
		return nil, err
	}
	return s, nil
}

// writeFileAtomic writes b to path, mode 0600, by rename.
func writeFileAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	err := os.WriteFile(tmp, b, 0o600)
	if err == nil {
		err = os.Rename(tmp, path)
	}
	return err
}

// Handle registers the handler for cmd; do it before Serve.
func (s *Server) Handle(cmd string, h Handler) { s.handlers[cmd] = h }

// HandleAsync registers a handler that runs in its own goroutine, so a long one (a sign-in) doesn't
// hold up the connection's later requests; do it before Serve. Its reply goes out when it returns.
func (s *Server) HandleAsync(cmd string, h Handler) {
	s.handlers[cmd] = h
	s.async[cmd] = true
}

// Serve accepts clients until Close, then returns nil.
func (s *Server) Serve() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			s.mu.Lock()
			closed := s.closed
			s.mu.Unlock()
			if closed {
				return nil
			}
			return err
		}
		c := &client{conn: conn, out: make(chan []byte, 256), done: make(chan struct{})}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			conn.Close()
			return nil
		}
		s.clients[c] = true
		s.wg.Add(2)
		s.mu.Unlock()
		fs.Infof(nil, "UI connected")
		go s.write(c)
		go s.read(c)
	}
}

// Emit sends an event to every authenticated client. It never blocks: a client with 256 lines
// queued is closed, and the UI reconnects and sends status.
func (s *Server) Emit(ev string, body any) {
	b, err := json.Marshal(body)
	if err != nil || len(b) < 2 || b[0] != '{' {
		fs.Errorf(nil, "event %s: cannot encode %T: %v", ev, body, err)
		return
	}
	line := []byte(`{"ev":"` + ev + `"`)
	if len(b) > 2 {
		line = append(line, ',')
	}
	line = append(append(line, b[1:]...), '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.clients {
		if !c.authed.Load() {
			continue
		}
		select {
		case c.out <- line:
		default:
			fs.Logf(nil, "UI too slow, dropping it")
			c.close()
		}
	}
}

// Clients is the number of connected clients.
func (s *Server) Clients() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.clients)
}

// Close stops accepting, closes every client and removes engine.json.
func (s *Server) Close() error {
	s.mu.Lock()
	s.closed = true
	for c := range s.clients {
		c.close()
	}
	s.mu.Unlock()
	s.ln.Close()
	s.wg.Wait()
	err := os.Remove(filepath.Join(s.dir, "engine.json"))
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return err
}

func (s *Server) write(c *client) {
	defer s.wg.Done()
	for {
		select {
		case b := <-c.out:
			if _, err := c.conn.Write(b); err != nil {
				c.close()
				return
			}
		case <-c.done:
			return
		}
	}
}

// reply builds the answer line to request id. An error that is not an *Error is rclone's.
func reply(id string, result any, err error) []byte {
	var b []byte
	if err == nil {
		m := map[string]any{"@": id, "ok": true, "result": result}
		if result == nil {
			m["result"] = struct{}{}
		}
		b, err = json.Marshal(m)
	}
	if err != nil {
		e := &Error{Code: "rclone", Message: err.Error()}
		errors.As(err, &e)
		b, _ = json.Marshal(map[string]any{"@": id, "ok": false,
			"error": map[string]string{"code": e.Code, "message": e.Message}})
	}
	return append(b, '\n')
}

func (s *Server) read(c *client) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.clients, c)
		idle := len(s.clients) == 0 && !s.closed
		s.mu.Unlock()
		c.close()
		fs.Infof(nil, "UI disconnected")
		if idle && s.OnIdle != nil {
			s.OnIdle()
		}
	}()
	// Any app can reach loopback: a connection that says nothing does not stay.
	c.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	sc := bufio.NewScanner(c.conn)
	sc.Buffer(make([]byte, 0, 4<<10), 1<<20)
	for sc.Scan() {
		line := append(json.RawMessage(nil), sc.Bytes()...)
		var r struct {
			At    string `json:"@"`
			Cmd   string `json:"cmd"`
			Token string `json:"token"`
			Proto int    `json:"proto"`
		}
		bad := json.Unmarshal(line, &r) != nil || r.Cmd == ""
		if !c.authed.Load() {
			// Nothing but a good hello gets past here, so the replies go straight to the
			// socket: the writer is not needed yet and the connection closes after them.
			if bad || r.Cmd != "hello" || subtle.ConstantTimeCompare([]byte(r.Token), []byte(s.token)) != 1 {
				fs.Logf(nil, "UI refused: bad hello")
				c.conn.Write(reply(r.At, nil, &Error{"auth", "hello with the token first"}))
				return
			}
			if r.Proto != 1 {
				c.conn.Write(reply(r.At, nil, &Error{"proto", "this engine speaks proto 1"}))
				return
			}
			// The reply goes in the queue before authed is set, so no event overtakes it.
			c.out <- reply(r.At, s.hello(), nil)
			c.authed.Store(true)
			c.conn.SetReadDeadline(time.Time{})
			continue
		}
		var res any
		var err error
		if bad {
			err = &Error{"bad_request", "need a JSON object with cmd"}
		} else if h := s.handlers[r.Cmd]; h == nil {
			err = &Error{"unknown_cmd", "unknown cmd " + r.Cmd}
		} else if s.async[r.Cmd] {
			go func(at string) {
				res, err := h(line)
				select {
				case c.out <- reply(at, res, err):
				case <-c.done:
				}
			}(r.At)
			continue
		} else {
			res, err = h(line)
		}
		select {
		case c.out <- reply(r.At, res, err):
		case <-c.done:
			return
		}
	}
	if err := sc.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
		fs.Logf(nil, "UI link: %v", err)
	}
}
