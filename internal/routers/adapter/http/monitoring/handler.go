package monitoring

import (
	"context"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/spf13/cast"
)

type LogStore interface {
	List(context.Context, string, uint64) (map[string]any, error)
	Detail(context.Context, string, string) (map[string]any, error)
	Delete(context.Context, string, string) error
	Retry(context.Context, string, string) error
}

type HistoryGateway interface {
	Operations(context.Context, int64, int64) ([]map[string]any, int64, error)
	DeleteOperation(context.Context, string) (int64, error)
	Workflows(context.Context, int64, int64) ([]map[string]any, int64, error)
}

type Log struct {
	store LogStore
	mgo   HistoryGateway
}

func NewLog(store LogStore, mgo HistoryGateway) *Log { return &Log{store, mgo} }
func (t *Log) List(w http.ResponseWriter, r *http.Request) {
	kind := r.FormValue("type")
	switch kind {
	case "error":
		kind = "fail"
	case "success":
	default:
		reply.APIError(w, http.StatusInternalServerError, berror.TypeErrorCode, berror.TypeErrorMsg)
		return
	}
	data, err := t.store.List(r.Context(), kind, cast.ToUint64(r.FormValue("cursor")))
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}

func (t *Log) Detail(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	msgType := r.FormValue("msgType")

	if id == "" || msgType == "" {
		// error
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, berror.MissParameterMsg)
		return
	}
	data, err := t.store.Detail(r.Context(), id, msgType)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}

func (t *Log) Retry(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	var input struct {
		ID      *string `json:"id"`
		MsgType string  `json:"msgType" validate:"omitempty,oneof=success fail"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := request.DecodeRequest(w, r, &input); err != nil {
			reply.BadRequest(w, err)
			return
		}
	}
	if err := request.CheckBodyID(r, input.ID); err != nil {
		reply.BadRequest(w, err)
		return
	}
	msgType := input.MsgType
	if msgType == "" {
		msgType = "success"
	}
	if err := t.store.Retry(r.Context(), id, msgType); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Log) Delete(w http.ResponseWriter, r *http.Request) {
	msgType := r.FormValue("msgType")
	score, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	if err := t.store.Delete(r.Context(), score, msgType); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Log) OptLogs(w http.ResponseWriter, r *http.Request) {
	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := request.Pager{
		Page:     page.Page,
		PageSize: page.PageSize,
	}
	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	data, total, err := t.mgo.Operations(r.Context(), dto.Page, dto.PageSize)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", data, total, dto.Page))
}

func (t *Log) DelOptLog(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	if _, err := t.mgo.DeleteOperation(r.Context(), id); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Log) WorkFlowLogs(w http.ResponseWriter, r *http.Request) {
	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := request.Pager{
		Page:     page.Page,
		PageSize: page.PageSize,
	}
	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	data, total, err := t.mgo.Workflows(r.Context(), dto.Page, dto.PageSize)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", data, total, dto.Page))
}
