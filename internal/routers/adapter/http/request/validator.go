package request

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

var InvalidParameterError = errors.New("invalid parameter")

var Validate = validator.New(validator.WithRequiredStructEnabled())

type Pager struct {
	Page     int64 `form:"page" validate:"gte=1" json:"page"`
	PageSize int64 `form:"pageSize" validate:"gte=1,lte=100" json:"pageSize"`
}
