package resp2

import (
	"bufio"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

type Config struct {
	Users           []User
	MaxConnections  int
	MaxFrameBytes   int
	MaxPayloadBytes int
	IdleTimeout     time.Duration
	RequestTimeout  time.Duration
	WriteTimeout    time.Duration
	// DeliveryLease bounds client silence; TOUCH resets it, never the original
	// Beanq execution deadline. MaxInFlight applies per configured subscription.
	DeliveryLease time.Duration
	MaxInFlight   int
	// RequestsPerSecond is a server-wide token bucket, including AUTH commands.
	RequestsPerSecond int
	// OnError receives backend errors for server-side observability. It must be
	// concurrency-safe and return promptly. Backend details never reach clients.
	OnError func(error)
}

type connection struct{ active bool }

// Server uses a connection-per-goroutine transport and a Publisher adapter.
// Commands within one connection execute serially, preserving pipeline order.
// A Server can serve once; pass a tls.Listener to Serve to enable TLS.
type Server struct {
	config           Config
	users            []credential
	mu               sync.Mutex
	listener         net.Listener
	started, closing bool
	connections      map[net.Conn]*connection
	wg               sync.WaitGroup
	ctx              context.Context
	cancel           context.CancelFunc
	consumerCtx      context.Context
	cancelConsumers  context.CancelFunc
	tokens           float64
	refill           time.Time
}

func New(config Config) (*Server, error) {
	if config.DeliveryLease == 0 {
		config.DeliveryLease = 30 * time.Second
	}
	if config.MaxInFlight == 0 {
		config.MaxInFlight = 64
	}
	if config.MaxConnections == 0 {
		config.MaxConnections = 256
	}
	if config.MaxFrameBytes == 0 {
		config.MaxFrameBytes = 2 << 20
	}
	if config.MaxPayloadBytes == 0 {
		config.MaxPayloadBytes = 1 << 20
	}
	if config.IdleTimeout == 0 {
		config.IdleTimeout = time.Minute
	}
	if config.RequestTimeout == 0 {
		config.RequestTimeout = 5 * time.Second
	}
	if config.WriteTimeout == 0 {
		config.WriteTimeout = 5 * time.Second
	}
	if config.RequestsPerSecond == 0 {
		config.RequestsPerSecond = 1000
	}
	if len(config.Users) == 0 || config.MaxConnections < 1 || config.MaxPayloadBytes < 1 || config.MaxFrameBytes < config.MaxPayloadBytes || config.IdleTimeout < 0 || config.RequestTimeout < 0 || config.WriteTimeout < 0 || config.RequestsPerSecond < 1 || config.DeliveryLease < 0 || config.MaxInFlight < 1 {
		return nil, errors.New("invalid RESP2 configuration")
	}
	s := &Server{config: config, connections: make(map[net.Conn]*connection), tokens: float64(config.RequestsPerSecond), refill: time.Now()}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.consumerCtx, s.cancelConsumers = context.WithCancel(s.ctx)
	seen := make(set[string])
	for _, user := range config.Users {
		if user.Password == "" || (user.Publisher == nil && user.Consumer == nil) || seen.Has(user.Username) {
			s.cancel()
			return nil, errors.New("users require unique usernames, passwords and a publisher or consumer")
		}
		seen.Add(user.Username)
		c := credential{username: sha256.Sum256([]byte(user.Username)), password: sha256.Sum256([]byte(user.Password)), publisher: user.Publisher, routes: make(set[Route])}
		for _, route := range user.Routes {
			if route.Channel == "" || route.Topic == "" {
				s.cancel()
				return nil, errors.New("routes must specify channel and topic")
			}
			c.routes.Add(route)
		}
		c.consumer = user.Consumer
		c.handlers = make(map[Subscription]*RemoteConsumeHandler)
		for _, sub := range user.Subscriptions {
			if user.Consumer == nil || !c.routes.Has(sub.Route) || (sub.Mode != Normal && sub.Mode != Delay && sub.Mode != Sequence) || c.handlers[sub] != nil {
				s.cancel()
				return nil, errors.New("invalid or duplicate consumer subscription")
			}
			c.handlers[sub] = newRemoteHandler(s.consumerCtx, config.DeliveryLease, config.MaxInFlight)
		}
		s.users = append(s.users, c)
	}
	// Do not retain plaintext credentials or mutable user slices.
	s.config.Users = nil
	return s, nil
}

func (s *Server) Serve(listener net.Listener) error {
	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		_ = listener.Close()
		return nil
	}
	if s.started {
		s.mu.Unlock()
		return errors.New("RESP2 server already started or closed")
	}
	s.started, s.listener = true, listener
	for i := range s.users {
		user := &s.users[i]
		for sub, handler := range user.handlers {
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				if err := user.consumer.Consume(s.consumerCtx, sub, handler); err != nil && s.consumerCtx.Err() == nil && s.config.OnError != nil {
					s.config.OnError(err)
				}
			}()
		}
	}
	s.mu.Unlock()
	for {
		conn, err := listener.Accept()
		if err != nil {
			s.mu.Lock()
			closing := s.closing
			s.mu.Unlock()
			if closing {
				return nil
			}
			return err
		}
		s.mu.Lock()
		if s.closing || len(s.connections) >= s.config.MaxConnections {
			s.mu.Unlock()
			_ = conn.Close()
			continue
		}
		state := &connection{}
		s.connections[conn] = state
		s.wg.Add(1)
		s.mu.Unlock()
		go s.serveConnection(conn, state)
	}
}

// Shutdown closes idle connections immediately, drains active commands and
// flushes their replies. Expiring ctx cancels requests and closes all sockets.
// Publishers must honor request cancellation so shutdown can finish promptly.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.closing = true
	s.cancelConsumers()
	if s.listener != nil {
		_ = s.listener.Close()
	}
	for conn, state := range s.connections {
		if !state.active {
			_ = conn.Close()
		}
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
		s.cancel()
		return nil
	case <-ctx.Done():
		s.cancel()
		s.mu.Lock()
		for conn := range s.connections {
			_ = conn.Close()
		}
		s.mu.Unlock()
		return ctx.Err()
	}
}

func (s *Server) allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.tokens += now.Sub(s.refill).Seconds() * float64(s.config.RequestsPerSecond)
	if s.tokens > float64(s.config.RequestsPerSecond) {
		s.tokens = float64(s.config.RequestsPerSecond)
	}
	s.refill = now
	if s.tokens < 1 {
		return false
	}
	s.tokens--
	return true
}

func (s *Server) serveConnection(conn net.Conn, state *connection) {
	defer func() {
		_ = conn.Close()
		s.mu.Lock()
		delete(s.connections, conn)
		s.mu.Unlock()
		s.wg.Done()
	}()
	r, w := bufio.NewReader(conn), bufio.NewWriter(conn)
	var user *credential
	for {
		_ = conn.SetReadDeadline(time.Now().Add(s.config.IdleTimeout))
		// TLS performs its handshake during the first read and may also write.
		_ = conn.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
		args, err := readCommand(r, s.config.MaxFrameBytes)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				_ = conn.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
				_ = failure("ERR invalid or oversized RESP2 command").write(w)
				_ = w.Flush()
			}
			return
		}
		s.mu.Lock()
		if s.closing {
			s.mu.Unlock()
			return
		}
		state.active = true
		s.mu.Unlock()
		response, closeConn := s.dispatch(args, &user)
		_ = conn.SetWriteDeadline(time.Now().Add(s.config.WriteTimeout))
		err = response.write(w)
		if err == nil {
			err = w.Flush()
		}
		s.mu.Lock()
		state.active = false
		closing := s.closing
		s.mu.Unlock()
		if err != nil || closeConn || closing {
			return
		}
	}
}
