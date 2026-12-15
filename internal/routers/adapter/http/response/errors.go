package response

import (
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
)

func APIError(w http.ResponseWriter, status int, code, message string) {
	result, release := response.Get()
	defer release()
	result.Code = code
	result.Msg = message
	_ = result.Json(w, status)
}

func BadRequest(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		APIError(w, http.StatusRequestEntityTooLarge, berror.MissParameterCode, "request body must not exceed 1 MiB")
		return
	}
	APIError(w, http.StatusBadRequest, berror.MissParameterCode, err.Error())
}
