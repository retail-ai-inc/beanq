package event

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/app/event"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

func writeEventError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidID):
		reply.BadRequest(w, err)
	case errors.Is(err, domain.ErrNotFound):
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "record not found")
	default:
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "event storage is unavailable")
	}
}

func HandleEventRetry(w http.ResponseWriter, r *http.Request, retry *event.Retry, logType string) {
	// Keep legacy UI bodies compatible, but only the path and stored record select the message.
	if r.Body != nil && r.ContentLength != 0 {
		var input struct {
			Data json.RawMessage `json:"data"`
		}
		if err := request.DecodeJSON(w, r, &input); err != nil {
			reply.BadRequest(w, err)
			return
		}
	}

	err := retry.Execute(r.Context(), r.PathValue("id"), logType)
	var invalid event.InvalidMessage
	switch {
	case err == nil:
		reply.Success(w, nil)
	case errors.As(err, &invalid):
		reply.APIError(w, http.StatusConflict, berror.TypeErrorCode, invalid.Error())
	case errors.Is(err, domain.ErrClaimed), errors.Is(err, domain.ErrSucceeded), errors.Is(err, domain.ErrUncertain), errors.Is(err, domain.ErrIncomplete):
		reply.APIError(w, http.StatusConflict, berror.PreventMultipleRetryCode, err.Error())
	default:
		writeEventError(w, err)
	}
}
