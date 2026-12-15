package workflow

import (
	"net/http"
	"strings"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/workflow"
)

type WorkFlow struct {
	Store workflow.Store
}

func NewWorkFlow(store workflow.Store) *WorkFlow { return &WorkFlow{Store: store} }

func (t *WorkFlow) List(w http.ResponseWriter, r *http.Request) {
	if t.Store == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "workflow storage is not configured")
		return
	}

	query := r.URL.Query()

	ctx := r.Context()

	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := workflow.Query{
		Page:     page.Page,
		PageSize: page.PageSize,
		Channel:  strings.TrimSpace(query.Get("channel")),
		Topic:    strings.TrimSpace(query.Get("topic")),
		Status:   strings.TrimSpace(query.Get("status")),
	}

	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	data, pages, err := workflow.List(ctx, t.Store, dto)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", data, pages, dto.Page))
}

func (t *WorkFlow) Delete(w http.ResponseWriter, r *http.Request) {
	if t.Store == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "workflow storage is not configured")
		return
	}

	ctx := r.Context()
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}

	count, err := t.Store.Delete(ctx, id)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}

	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "workflow not found")
		return
	}

	reply.Success(w, count)
}
