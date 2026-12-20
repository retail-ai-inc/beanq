package resp2

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type publishFunc func(context.Context, PublishRequest) (string, error)

func (f publishFunc) Publish(ctx context.Context, r PublishRequest) (string, error) { return f(ctx, r) }

func startTestServer(t *testing.T, p Publisher, configure func(*Config)) (net.Conn, *Server) {
	t.Helper()
	cfg := Config{Users: []User{{Username: "default", Password: "secret", Routes: []Route{{"c", "t"}}, Publisher: p}}}
	if configure != nil {
		configure(&cfg)
	}
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	t.Cleanup(func() {
		_ = c.Close()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := s.Shutdown(ctx); err != nil {
			t.Error(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(time.Second):
			t.Error("Serve did not stop")
		}
	})
	return c, s
}

func readReply(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(line, "$") {
		n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
		if err != nil {
			t.Fatal(err)
		}
		b := make([]byte, n+2)
		if _, err := io.ReadFull(r, b); err != nil {
			t.Fatal(err)
		}
		return string(b[:n])
	}
	return strings.TrimSuffix(line, "\r\n")
}

func TestServerPipelinePermissionsAndModes(t *testing.T) {
	requests := make(chan PublishRequest, 3)
	c, _ := startTestServer(t, publishFunc(func(_ context.Context, r PublishRequest) (string, error) { requests <- r; return r.ID, nil }), nil)
	r := bufio.NewReader(c)
	commands := []string{
		frame("PING"), frame("AUTH", "secret"), frame("CLIENT", "SETINFO", "LIB-NAME", "phpredis"),
		frame("SELECT", "0"), frame("BQ.PUBLISH", "denied", "t", "x"),
		frame("BQ.PUBLISH", "c", "t", "a\x00\r\nb", "ID", "id1"),
		frame("BQ.PUBLISHAT", "c", "t", "1793440800000", "x", "PRIORITY", "9", "ID", "id2"),
		frame("BQ.PUBLISHSEQ", "c", "t", "order-1", "x", "ID", "id3"), frame("QUIT"),
	}
	if _, err := io.WriteString(c, strings.Join(commands, "")); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"-NOAUTH authentication required", "+OK", "+OK", "+OK", "-NOPERM queue access denied", "id1", "id2", "id3", "+OK"} {
		if got := readReply(t, r); got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
	a, b, d := <-requests, <-requests, <-requests
	if a.Mode != Normal || string(a.Payload) != "a\x00\r\nb" || b.Mode != Delay || b.Priority != 9 || b.ExecuteAt.UnixMilli() != 1793440800000 || d.Mode != Sequence || d.OrderKey != "order-1" {
		t.Fatalf("bad requests: %+v %+v %+v", a, b, d)
	}
}

func TestPublishValidation(t *testing.T) {
	for _, args := range [][]string{
		{"BQ.PUBLISH"}, {"BQ.PUBLISH", "", "t", "x"},
		{"BQ.PUBLISH", "c", "t", "x", "ID"}, {"BQ.PUBLISH", "c", "t", "x", "ID", "a", "ID", "b"},
		{"BQ.PUBLISH", "c", "t", "x", "PRIORITY", "1"}, {"BQ.PUBLISH", "c", "t", "x", "BAD", "x"},
		{"BQ.PUBLISHAT", "c", "t", "-1", "x"}, {"BQ.PUBLISHAT", "c", "t", "1", "x", "PRIORITY", "1000"},
		{"BQ.PUBLISHSEQ", "c", "t", "", "x"},
	} {
		var raw [][]byte
		for _, a := range args {
			raw = append(raw, []byte(a))
		}
		if _, err := parsePublish(raw, args[0]); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestBackendErrorIsPrivateAndTimeoutCancels(t *testing.T) {
	errorsSeen := make(chan error, 1)
	c, _ := startTestServer(t, publishFunc(func(ctx context.Context, _ PublishRequest) (string, error) {
		<-ctx.Done()
		return "", errors.Join(ctx.Err(), errors.New("private backend credential"))
	}), func(c *Config) {
		c.RequestTimeout = 10 * time.Millisecond
		c.OnError = func(err error) { errorsSeen <- err }
	})
	_, _ = io.WriteString(c, frame("AUTH", "secret")+frame("BQ.PUBLISH", "c", "t", "x"))
	r := bufio.NewReader(c)
	_ = readReply(t, r)
	if got := readReply(t, r); !strings.HasPrefix(got, "-BQ_UNKNOWN ") || strings.Contains(got, "private") {
		t.Fatal(got)
	}
	if !errors.Is(<-errorsSeen, context.DeadlineExceeded) {
		t.Fatal("missing timeout")
	}
}

func TestFailedAuthClosesConnection(t *testing.T) {
	c, _ := startTestServer(t, publishFunc(func(context.Context, PublishRequest) (string, error) { t.Error("unexpected publish"); return "", nil }), nil)
	_, _ = io.WriteString(c, frame("AUTH", "secret")+frame("AUTH", "wrong")+frame("BQ.PUBLISH", "c", "t", "x"))
	r := bufio.NewReader(c)
	_ = readReply(t, r)
	if got := readReply(t, r); !strings.HasPrefix(got, "-WRONGPASS") {
		t.Fatal(got)
	}
	if _, err := r.ReadByte(); err == nil {
		t.Fatal("connection remained open")
	}
}

func TestRateLimitAndPayloadLimit(t *testing.T) {
	for _, test := range []struct {
		name       string
		configure  func(*Config)
		wire, want string
	}{
		{"rate", func(c *Config) { c.RequestsPerSecond = 1 }, frame("AUTH", "secret") + frame("PING"), "-BQ_BUSY"},
		{"payload", func(c *Config) { c.MaxPayloadBytes = 1 }, frame("AUTH", "secret") + frame("BQ.PUBLISH", "c", "t", "xx"), "-BQ_TOO_LARGE"},
	} {
		t.Run(test.name, func(t *testing.T) {
			c, _ := startTestServer(t, publishFunc(func(context.Context, PublishRequest) (string, error) { t.Error("unexpected publish"); return "", nil }), test.configure)
			_, _ = io.WriteString(c, test.wire)
			r := bufio.NewReader(c)
			_ = readReply(t, r)
			if got := readReply(t, r); !strings.HasPrefix(got, test.want) {
				t.Fatal(got)
			}
		})
	}
}

func TestShutdownDrainsActivePublish(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	c, s := startTestServer(t, publishFunc(func(context.Context, PublishRequest) (string, error) {
		close(started)
		<-release
		return "accepted", nil
	}), nil)
	_, _ = io.WriteString(c, frame("AUTH", "secret")+frame("BQ.PUBLISH", "c", "t", "x"))
	r := bufio.NewReader(c)
	_ = readReply(t, r)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("publish did not start")
	}
	done := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		done <- s.Shutdown(ctx)
	}()
	// Wait for shutdown to stop acceptance, without relying on scheduling sleeps.
	deadline := time.After(time.Second)
	for {
		s.mu.Lock()
		closing := s.closing
		s.mu.Unlock()
		if closing {
			break
		}
		select {
		case <-deadline:
			t.Fatal("shutdown did not start")
		case err := <-done:
			t.Fatalf("shutdown returned before publish completed: %v", err)
		default:
			runtime.Gosched()
		}
	}
	close(release)
	if got := readReply(t, r); got != "accepted" {
		t.Fatal(got)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestShutdownDeadlineCancelsPublish(t *testing.T) {
	started, canceled := make(chan struct{}), make(chan struct{})
	c, s := startTestServer(t, publishFunc(func(ctx context.Context, _ PublishRequest) (string, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return "", ctx.Err()
	}), nil)
	_, _ = io.WriteString(c, frame("AUTH", "secret")+frame("BQ.PUBLISH", "c", "t", "x"))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("publish did not start")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := s.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown=%v", err)
	}
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("publish was not canceled")
	}
}
