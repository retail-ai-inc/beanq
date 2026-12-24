package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
)

const (
	SourceRoot   = "root"
	SourceLocal  = "local"
	SourceGoogle = "google"
)

var ErrSession = errors.New("session expired or revoked")
var ErrSessionStorage = errors.New("session storage is unavailable")

type Subject struct {
	UserName  string
	AccountID string
	Version   string
	Source    string
}

type Session struct {
	bjwt.Claim
	Subject Subject
}

type Backend interface {
	Put(context.Context, Session, time.Duration) error
	Get(context.Context, string) (Session, error)
	Delete(context.Context, string) error
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

type Manager struct {
	Config  ui.Ui
	Backend Backend
}

func NewManager(config ui.Ui, backend Backend) *Manager {
	return &Manager{Config: config, Backend: backend}
}

// RootSubject binds root sessions to the configured credentials without storing
// a password or a publicly guessable password digest in the session record.
func (m *Manager) RootSubject() Subject {
	mac := hmac.New(sha256.New, []byte(m.Config.JwtKey))
	_, _ = mac.Write([]byte(m.Config.Root.Password))
	return Subject{UserName: m.Config.Root.UserName, AccountID: "root", Version: hex.EncodeToString(mac.Sum(nil)), Source: SourceRoot}
}

func (m *Manager) Issue(ctx context.Context, subject Subject, ttl time.Duration) (string, time.Time, error) {
	maximum := m.Config.ExpiresAt
	if maximum <= 0 || maximum > 24*time.Hour {
		maximum = 2 * time.Hour
	}
	if ttl <= 0 || ttl > maximum {
		ttl = maximum
	}
	if subject.UserName == "" || subject.AccountID == "" || subject.Version == "" {
		return "", time.Time{}, ErrSession
	}
	if subject.Source == SourceRoot {
		if subject != m.RootSubject() {
			return "", time.Time{}, ErrSession
		}
	} else if subject.UserName == m.Config.Root.UserName || (subject.Source != SourceLocal && subject.Source != SourceGoogle) {
		return "", time.Time{}, ErrSession
	}
	expires := jwt.NewNumericDate(time.Now().Add(ttl))
	if !expires.Time.After(time.Now()) {
		return "", time.Time{}, ErrSession
	}
	claim := bjwt.Claim{UserName: subject.UserName, RegisteredClaims: jwt.RegisteredClaims{
		ID: rand.Text(), IssuedAt: jwt.NewNumericDate(time.Now()), Issuer: m.Config.Issuer, Subject: m.Config.Subject, ExpiresAt: expires,
	}}
	token, err := bjwt.MakeHsToken(claim, []byte(m.Config.JwtKey))
	if err != nil {
		return "", time.Time{}, err
	}
	if m.Backend == nil {
		return "", time.Time{}, ErrSessionStorage
	}
	if err := m.Backend.Put(ctx, Session{Claim: claim, Subject: subject}, time.Until(expires.Time)); err != nil {
		return "", time.Time{}, ErrSessionStorage
	}
	return token, expires.Time, nil
}

func (m *Manager) Authenticate(ctx context.Context, token string) (*Session, error) {
	claim, err := Verify(token, m.Config)
	if err != nil || claim.ID == "" {
		return nil, ErrSession
	}
	if m.Backend == nil {
		return nil, ErrSessionStorage
	}
	session, err := m.Backend.Get(ctx, claim.ID)
	if errors.Is(err, ErrSession) {
		return nil, ErrSession
	}
	if err != nil {
		return nil, ErrSessionStorage
	}
	if session.ID != claim.ID || session.UserName != claim.UserName || session.Subject.UserName != claim.UserName || session.ExpiresAt == nil || !session.ExpiresAt.Time.Equal(claim.ExpiresAt.Time) {
		return nil, ErrSession
	}
	if session.Subject.Source == SourceRoot {
		if session.Subject != m.RootSubject() {
			return nil, ErrSession
		}
	} else if session.Subject.UserName == m.Config.Root.UserName || session.Subject.AccountID == "" || session.Subject.Version == "" || (session.Subject.Source != SourceLocal && session.Subject.Source != SourceGoogle) {
		return nil, ErrSession
	}
	return &session, nil
}

func (m *Manager) Revoke(ctx context.Context, token string) error {
	claim, err := Verify(token, m.Config)
	if err != nil || claim.ID == "" {
		return ErrSession
	}
	if m.Backend == nil {
		return ErrSessionStorage
	}
	if err := m.Backend.Delete(ctx, claim.ID); err != nil {
		return ErrSessionStorage
	}
	return nil
}

// MemoryBackend is used by isolated routers without a Redis dependency. The
// application bootstrap supplies Redis whenever the UI serves real requests.
// Entries expire and the total count is bounded.
type MemoryBackend struct {
	mu       sync.Mutex
	sessions map[string]Session
	attempts map[string]attempt
}
type attempt struct {
	count   int
	expires time.Time
}

func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{sessions: map[string]Session{}, attempts: map[string]attempt{}}
}
func (b *MemoryBackend) Put(_ context.Context, s Session, _ time.Duration) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for key, s := range b.sessions {
		if s.ExpiresAt == nil || !time.Now().Before(s.ExpiresAt.Time) {
			delete(b.sessions, key)
		}
	}
	if len(b.sessions) >= 10000 {
		return ErrSessionStorage
	}
	b.sessions[s.ID] = s
	return nil
}
func (b *MemoryBackend) Get(_ context.Context, id string) (Session, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s, ok := b.sessions[id]
	if !ok || s.ExpiresAt == nil || !time.Now().Before(s.ExpiresAt.Time) {
		delete(b.sessions, id)
		return Session{}, ErrSession
	}
	return s, nil
}
func (b *MemoryBackend) Delete(_ context.Context, id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.sessions, id)
	return nil
}
func (b *MemoryBackend) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for key, a := range b.attempts {
		if !now.Before(a.expires) {
			delete(b.attempts, key)
		}
	}
	a := b.attempts[key]
	if !now.Before(a.expires) {
		a = attempt{expires: now.Add(window)}
	}
	if a.count >= limit {
		return false, nil
	}
	if len(b.attempts) >= 10000 && a.count == 0 {
		return false, nil
	}
	a.count++
	b.attempts[key] = a
	return true, nil
}
