package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	eventhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/mongo"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestParsePageBoundaries(t *testing.T) {
	for _, tc := range []struct {
		query      string
		page, size int64
		invalid    bool
	}{
		{"", 1, 20, false}, {"?page=2&pageSize=100", 2, 100, false},
		{"?page=0", 0, 0, true}, {"?pageSize=0", 0, 0, true}, {"?page=-1", 0, 0, true},
		{"?page=abc", 0, 0, true}, {"?pageSize=", 0, 0, true}, {"?pageSize=101", 0, 0, true},
		{"?page=1&page=2", 0, 0, true}, {"?page=9223372036854775807&pageSize=100", 0, 0, true},
	} {
		t.Run(tc.query, func(t *testing.T) {
			page, err := request.ParsePage(httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/"+tc.query, nil))
			if (err != nil) != tc.invalid {
				t.Fatalf("page=%+v err=%v", page, err)
			}
			if !tc.invalid && (page.Page != tc.page || page.PageSize != tc.size) {
				t.Fatal(page)
			}
		})
	}
}

func TestEventEditRejectsConflictingPathID(t *testing.T) {
	for _, body := range []string{`{"id":"other","payload":"x"}`, `{"id":{},"payload":"x"}`, `{"id":[],"payload":"x"}`} {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodPatch, "/", strings.NewReader(body))
		r.SetPathValue("id", bson.NewObjectID().Hex())
		w := httptest.NewRecorder()
		(&eventhttp.EventLog{}).Edit(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body=%s status=%d", body, w.Code)
		}
	}
}

func TestRedisNamespaceBoundary(t *testing.T) {
	for _, key := range []string{"app2:key", "application:key", "app", ""} {
		if redisstore.OwnsRedisKey(key, "app") {
			t.Fatal(key)
		}
	}
	if !redisstore.OwnsRedisKey("app:key", "app") || !redisstore.OwnsRedisKey("other:key", "") {
		t.Fatal("valid key denied")
	}
	if got := redisstore.RedisKeyPattern("app", "*"); got != "app:*" {
		t.Fatal(got)
	}
	if got := redisstore.RedisKeyPattern("app", "app:jobs*"); got != "app:jobs*" {
		t.Fatal(got)
	}
	if got := redisstore.RedisKeyPattern("app*", "*"); got != `app\*:*` {
		t.Fatal(got)
	}
}

type retryTestStore struct {
	mu          sync.Mutex
	record      bson.M
	claimed     bool
	completed   int
	completeErr error
	succeeded   bool
}

func (s *retryTestStore) EventRetryCheck(context.Context, string) (bool, error) {
	return !s.succeeded, nil
}

func (s *retryTestStore) ScopedEvent(context.Context, string, string) (bson.M, error) {
	return s.record, nil
}

func (s *retryTestStore) ClaimEventRetry(context.Context, string, string, string) (bson.M, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimed {
		return nil, mongo.ErrNoDocuments
	}
	s.claimed = true
	return s.record, nil
}

func (s *retryTestStore) ReleaseEventRetry(context.Context, string, string, string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claimed = false
	return nil
}

func (s *retryTestStore) CompleteEventRetry(context.Context, string, string, string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.completed++
	return s.completeErr
}

type retryTestPublisher struct {
	mu    sync.Mutex
	calls int
	data  map[string]any
	err   error
}

func (p *retryTestPublisher) Publish(_ context.Context, data map[string]any) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	p.data = data
	return p.err
}

func retryFixture() bson.M {
	return bson.M{
		"id": "stored-message", "channel": "channel", "topic": "topic", "moodType": "normal",
		"payload": "stored-payload", "status": bstatus.StatusFailed, "tenantCode": "tenant", "priority": int32(3),
		"_id": bson.NewObjectID(), "uiRetry": bson.M{"token": "private"},
	}
}

func runRetry(s *retryTestStore, p *retryTestPublisher, body string) int {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(body))
	r.SetPathValue("id", bson.NewObjectID().Hex())
	w := httptest.NewRecorder()
	cmd := event.NewRetry(mongostore.Retries{RetryStore: s}, p.Publish)
	eventhttp.HandleEventRetry(w, r, cmd, bstatus.Logic)
	return w.Code
}

func TestRetryUsesStoredRecordAndClaimsOnce(t *testing.T) {
	s := &retryTestStore{record: retryFixture()}
	p := &retryTestPublisher{}
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for range 2 {
		wg.Go(func() { codes <- runRetry(s, p, `{"data":{"id":"forged","payload":"forged"}}`) })
	}
	wg.Wait()
	close(codes)
	successes, conflicts := 0, 0
	for code := range codes {
		if code == 200 {
			successes++
		}
		if code == 409 {
			conflicts++
		}
	}
	if successes != 1 || conflicts != 1 || p.calls != 1 || s.completed != 1 {
		t.Fatalf("success=%d conflict=%d publishes=%d completed=%d", successes, conflicts, p.calls, s.completed)
	}
	if p.data["id"] != "stored-message" || p.data["payload"] != "stored-payload" || p.data["tenantCode"] != "tenant" {
		t.Fatal(p.data)
	}
	if _, ok := p.data["uiRetry"]; ok {
		t.Fatal("control metadata published")
	}
	if _, ok := p.data["_id"]; ok {
		t.Fatal("database metadata published")
	}
}

func TestRetryUncertainPublishAndCleanupNeverRepublish(t *testing.T) {
	for _, completionFailure := range []bool{false, true} {
		s := &retryTestStore{record: retryFixture()}
		p := &retryTestPublisher{}
		if completionFailure {
			s.completeErr = errors.New("mongo offline")
		} else {
			p.err = errors.New("redis timeout")
		}
		if code := runRetry(s, p, ""); code != 409 {
			t.Fatal(code)
		}
		if code := runRetry(s, p, ""); code != 409 {
			t.Fatal(code)
		}
		if p.calls != 1 || !s.claimed {
			t.Fatalf("calls=%d claimed=%v", p.calls, s.claimed)
		}
	}
}

func TestRetryRejectsInvalidStoredMessageBeforeClaim(t *testing.T) {
	for _, field := range []string{"status", "id", "moodType", "payload"} {
		record := retryFixture()
		delete(record, field)
		s := &retryTestStore{record: record}
		p := &retryTestPublisher{}
		if code := runRetry(s, p, ""); code != 409 {
			t.Fatal(code)
		}
		if s.claimed || p.calls != 0 {
			t.Fatal("invalid record was claimed or published")
		}
	}
}

func TestRetryAlreadySucceededIsNotClaimed(t *testing.T) {
	s := &retryTestStore{record: retryFixture(), succeeded: true}
	p := &retryTestPublisher{}
	if code := runRetry(s, p, ""); code != 409 || s.claimed || p.calls != 0 {
		t.Fatalf("code=%d claimed=%v calls=%d", code, s.claimed, p.calls)
	}
}
