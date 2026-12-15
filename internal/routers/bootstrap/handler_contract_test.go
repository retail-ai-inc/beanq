package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	eventhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/event"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	workflowhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/workflow"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/workflow"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type eventListStub struct {
	domain.Gateway
	filter     bson.M
	page, size int64
	failure    error
}

func (s *eventListStub) List(_ context.Context, filter domain.Filter, page, size int64) ([]domain.Record, float64, error) {
	s.filter, s.page, s.size = filter.Fields(), page, size
	return []domain.Record{{"id": "message"}}, 1, s.failure
}

func TestEventsHandlerAcceptsBrowserEmptyFilters(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = context.WithValue(ctx, sse.EventName{}, "event_log")
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/events?page=1&pageSize=10&id=&status=&moodType=&topicName=", nil)
	w := &streamRecorder{ResponseRecorder: httptest.NewRecorder(), cancel: cancel, stopAfter: 1}
	store := &eventListStub{}
	eventhttp.NewEventLog(event.New(store), nil).List(w, r)
	if !reflect.DeepEqual(store.filter, bson.M{"logType": bstatus.Logic}) || store.page != 1 || store.size != 10 {
		t.Fatalf("filter=%v page=%d size=%d", store.filter, store.page, store.size)
	}
	results := streamResults(t, w.Body.String())
	if len(results) != 1 || results[0].Code != "0000" || !strings.Contains(w.Body.String(), "event:event_log") {
		t.Fatal(w.Body.String())
	}
	data := results[0].Data.(map[string]any)
	if data["cursor"] != float64(1) || data["total"] != float64(1) || data["data"] == nil {
		t.Fatal(data)
	}
}

func TestDLQHandlerStorageFailureUsesHTTPError(t *testing.T) {
	w := httptest.NewRecorder()
	eventhttp.NewDlq(event.New(&eventListStub{failure: errors.New("secret")}), nil).List(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?page=1&pageSize=10", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

type workflowStub struct {
	page    workflow.Query
	deleted string
}

func (s *workflowStub) List(_ context.Context, page workflow.Query) ([]map[string]any, int64, error) {
	s.page = page
	return []map[string]any{{"name": "workflow"}}, 21, nil
}

func (s *workflowStub) Delete(_ context.Context, id string) (int64, error) {
	s.deleted = id
	return 1, nil
}

func TestWorkflowHandlerPreservesPageCountContract(t *testing.T) {
	store := &workflowStub{}
	w := httptest.NewRecorder()
	(&workflowhttp.WorkFlow{Store: store}).List(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/?page=2&pageSize=10", nil))
	var result struct{ Data map[string]any }
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || result.Data["total"] != float64(3) || result.Data["cursor"] != float64(2) || store.page.PageSize != 10 {
		t.Fatal(w.Body.String())
	}
}

func TestWorkflowDeleteUsesPathID(t *testing.T) {
	id := bson.NewObjectID()
	store := &workflowStub{}
	w := httptest.NewRecorder()
	r := httptest.NewRequestWithContext(context.Background(), http.MethodDelete, "/", nil)
	r.SetPathValue("id", id.Hex())
	(&workflowhttp.WorkFlow{Store: store}).Delete(w, r)
	if w.Code != 200 || store.deleted != id.Hex() {
		t.Fatalf("status=%d id=%s", w.Code, store.deleted)
	}
}

func TestTypedEventEditRejectsBadBodiesBeforeStorage(t *testing.T) {
	for _, body := range []string{`{}`, `{"payload":"x","unknown":1}`, `{"id":"other","payload":"x"}`, `{"payload":12}`} {
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(context.Background(), http.MethodPatch, "/", strings.NewReader(body))
		r.SetPathValue("id", bson.NewObjectID().Hex())
		(&eventhttp.EventLog{}).Edit(w, r)
		if w.Code != 400 {
			t.Fatalf("body=%s status=%d", body, w.Code)
		}
	}
}

func TestStorageErrorDoesNotExposeBackendDetails(t *testing.T) {
	w := httptest.NewRecorder()
	reply.StorageError(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil), errors.New("password=secret"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "secret") {
		t.Fatal(w.Body.String())
	}
}

func TestSuccessPreservesLegacyRowsEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	reply.Success(w, reply.LegacyPage("rows", []string{"tenant"}, int64(1), 2))
	var result struct {
		Code string
		Data map[string]any
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Code != "0000" || result.Data["rows"] == nil || result.Data["total"] != float64(1) || result.Data["cursor"] != float64(2) {
		t.Fatal(w.Body.String())
	}
}
