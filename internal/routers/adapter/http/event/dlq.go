package event

import (
	"net/http"
	"strings"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bstatus"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	api "github.com/retail-ai-inc/beanq/v4/internal/routers/client/event"
)

type Dlq struct {
	service api.Service
	retry   *event.Retry
}

func NewDlq(store api.Service, retry *event.Retry) *Dlq {
	return &Dlq{service: store, retry: retry}
}

func (t *Dlq) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := api.DeadLetterQuery{
		Id:       strings.TrimSpace(query.Get("id")),
		Status:   strings.TrimSpace(query.Get("status")),
		MoodType: strings.TrimSpace(query.Get("moodType")),
		Topic:    strings.TrimSpace(query.Get("topicName")),
		Page:     page.Page,
		PageSize: page.PageSize,
	}

	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	result, err := t.service.DeadLetters(r.Context(), dto)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", result.Records, result.Total, dto.Page))
}

func (t *Dlq) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	count, err := t.service.DeleteDeadLetter(r.Context(), id)
	if err != nil {
		writeEventError(w, err)
		return
	}
	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "dead letter not found")
		return
	}
	reply.Success(w, count)
}

func (t *Dlq) Retry(w http.ResponseWriter, r *http.Request) {
	HandleEventRetry(w, r, t.retry, bstatus.Dlq)
}
