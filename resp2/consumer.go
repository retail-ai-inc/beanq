package resp2

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	beanq "github.com/retail-ai-inc/beanq/v4"
)

// Subscription is a fixed, administrator-configured consumer engine. Clients
// cannot create arbitrary engines or choose Redis consumer groups.
type Subscription struct {
	Mode Mode
	Route
}

type Consumer interface {
	Consume(context.Context, Subscription, beanq.IConsumeHandle) error
}

type BeanqConsumer struct{ client *beanq.Client }

func NewBeanqConsumer(client *beanq.Client) (*BeanqConsumer, error) {
	if client == nil {
		return nil, errors.New("beanq client is required")
	}
	return &BeanqConsumer{client}, nil
}

func (c *BeanqConsumer) Consume(ctx context.Context, sub Subscription, handler beanq.IConsumeHandle) error {
	return c.client.ConsumeRemote(ctx, string(sub.Mode), sub.Channel, sub.Topic, handler)
}

var (
	errDeliveryExpired = errors.New("remote delivery expired")
	errRemoteFailed    = errors.New("remote handler reported failure")
)

type delivery struct {
	token   string
	message beanq.Message
	ctx     context.Context
	expires time.Time
	fetched bool
	result  chan error
	wake    chan struct{}
}

// RemoteConsumeHandler bridges one existing callback engine to remote clients.
// It never acknowledges Redis itself. Each retry calls Handle again and gets a
// fresh token. The original callback context is the hard execution deadline.
type RemoteConsumeHandler struct {
	ctx        context.Context
	lease      time.Duration
	queue      chan *delivery
	slots      chan struct{}
	mu         sync.Mutex
	deliveries map[string]*delivery
}

func newRemoteHandler(ctx context.Context, lease time.Duration, capacity int) *RemoteConsumeHandler {
	return &RemoteConsumeHandler{ctx: ctx, lease: lease, queue: make(chan *delivery, capacity), slots: make(chan struct{}, capacity), deliveries: make(map[string]*delivery)}
}

func (h *RemoteConsumeHandler) Handle(ctx context.Context, message *beanq.Message) error {
	select {
	case h.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	case <-h.ctx.Done():
		return h.ctx.Err()
	}
	defer func() { <-h.slots }()
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return err
	}
	d := &delivery{token: hex.EncodeToString(token[:]), message: *message, ctx: ctx, result: make(chan error, 1), wake: make(chan struct{}, 1)}
	h.mu.Lock()
	h.deliveries[d.token] = d
	h.mu.Unlock()
	defer func() { h.mu.Lock(); delete(h.deliveries, d.token); h.mu.Unlock() }()
	select {
	case h.queue <- d:
	case <-ctx.Done():
		return ctx.Err()
	case <-h.ctx.Done():
		return h.ctx.Err()
	}
	for {
		h.mu.Lock()
		wait := h.lease
		if d.fetched {
			wait = time.Until(d.expires)
		}
		h.mu.Unlock()
		timer := time.NewTimer(max(wait, 0))
		select {
		case result := <-d.result:
			timer.Stop()
			return result
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-h.ctx.Done():
			timer.Stop()
			return h.ctx.Err()
		case <-d.wake:
			timer.Stop()
		case <-timer.C:
			h.mu.Lock()
			expired := h.deliveries[d.token] == d && d.fetched && !time.Now().Before(d.expires)
			if expired {
				delete(h.deliveries, d.token)
			}
			h.mu.Unlock()
			if expired {
				return errDeliveryExpired
			}
		}
	}
}

func (h *RemoteConsumeHandler) fetch(ctx context.Context) (*delivery, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-h.ctx.Done():
			return nil, h.ctx.Err()
		case d := <-h.queue:
			h.mu.Lock()
			live := h.deliveries[d.token] == d && d.ctx.Err() == nil && h.ctx.Err() == nil
			if live {
				d.fetched = true
				d.expires = time.Now().Add(h.lease)
			}
			h.mu.Unlock()
			if !live {
				continue
			}
			select {
			case d.wake <- struct{}{}:
			default:
			}
			return d, nil
		}
	}
}

// resolve and touch are serialized with expiration, so a stale completion can
// never acknowledge a later callback attempt. Tokens are scoped to this user.
func (h *RemoteConsumeHandler) update(token string, action string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.deliveries[token]
	if d == nil || !d.fetched || d.ctx.Err() != nil || h.ctx.Err() != nil || !time.Now().Before(d.expires) {
		return false
	}
	if action == "BQ.TOUCH" {
		d.expires = time.Now().Add(h.lease)
		select {
		case d.wake <- struct{}{}:
		default:
		}
		return true
	}
	delete(h.deliveries, token)
	var result error
	if action == "BQ.NACK" {
		result = errRemoteFailed
	}
	d.result <- result
	return true
}
