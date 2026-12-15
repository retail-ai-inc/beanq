package event

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"context"

	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/event"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

func TestEventListAllowsEmptySearchFields(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/events?page=1&pageSize=10&id=&status=&moodType=&topicName=", nil)
	page, err := request.ParsePage(r)
	if err != nil {
		t.Fatal(err)
	}
	query := r.URL.Query()
	dto := api.Query{Id: query.Get("id"), Status: query.Get("status"), MoodType: query.Get("moodType"), Topic: query.Get("topicName"), Page: page.Page, PageSize: page.PageSize}
	if err := request.Validate.Struct(&dto); err != nil {
		t.Fatal(err)
	}
	if got := (domain.Filter{Kind: bstatus.Logic, ID: dto.Id, Status: dto.Status, Topic: dto.Topic, MoodType: dto.MoodType}).Fields(); !reflect.DeepEqual(got, map[string]any{"logType": bstatus.Logic}) {
		t.Fatal(got)
	}
	if page.Page != 1 || page.PageSize != 10 {
		t.Fatal(page)
	}
	dlq := api.DeadLetterQuery{Page: page.Page, PageSize: page.PageSize}
	if err := request.Validate.Struct(&dlq); err != nil {
		t.Fatal(err)
	}
}

func TestEventListIncludesOnlyProvidedFilters(t *testing.T) {
	dto := api.Query{Id: "message", Status: "failed", MoodType: "normal", Topic: "orders", Page: 1, PageSize: 10}
	if err := request.Validate.Struct(&dto); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"id": "message", "status": "failed", "moodType": "normal", "topic": "orders", "logType": bstatus.Logic}
	if got := (domain.Filter{Kind: bstatus.Logic, ID: dto.Id, Status: dto.Status, Topic: dto.Topic, MoodType: dto.MoodType}).Fields(); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	dto.Status = "invalid"
	if err := request.Validate.Struct(&dto); err == nil {
		t.Fatal("invalid status accepted")
	}
}
