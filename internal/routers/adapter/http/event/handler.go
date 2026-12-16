package event

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/sse"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/event"
)

type EventLog struct {
	service api.Service
	retry   *event.Retry
}

func NewEventLog(store api.Service, retry *event.Retry) *EventLog {
	return &EventLog{service: store, retry: retry}
}

func (t *EventLog) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := api.Query{
		Page: page.Page, PageSize: page.PageSize,
		Id:       strings.TrimSpace(query.Get("id")),
		Status:   strings.TrimSpace(query.Get("status")),
		MoodType: strings.TrimSpace(query.Get("moodType")),
		Topic:    strings.TrimSpace(query.Get("topicName")),
	}
	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	_ = sse.Data(w, r, sse.Name(r), sse.Options{Interval: 5 * time.Second, ContinueOnError: true}, func(ctx context.Context) (any, error) {
		result, err := t.service.List(ctx, dto)
		return reply.LegacyPage("data", result.Records, result.Total, dto.Page), err
	})
}

func (t *EventLog) Detail(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	data, err := t.service.Detail(r.Context(), id)
	if err != nil {
		writeEventError(w, err)
		return

	}
	reply.Success(w, data)
}

func (t *EventLog) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	count, err := t.service.Delete(r.Context(), id)
	if err != nil {
		writeEventError(w, err)
		return
	}
	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "event not found")
		return
	}
	reply.Success(w, count)
}

func (t *EventLog) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	var input api.EditCommand
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}
	if err := request.CheckBodyID(r, input.ID); err != nil {
		reply.BadRequest(w, err)
		return
	}

	count, err := t.service.Edit(r.Context(), id, *input.Payload)
	if err != nil {
		writeEventError(w, err)
		return

	}
	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "event not found")
		return
	}
	reply.Success(w, count)
}

func (t *EventLog) Retry(w http.ResponseWriter, r *http.Request) {
	HandleEventRetry(w, r, t.retry, bstatus.Logic)
}
