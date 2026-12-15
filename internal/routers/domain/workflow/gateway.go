package workflow

import "context"

type Query struct {
	Page     int64  `form:"page" validate:"omitempty,gte=1" json:"page"`
	PageSize int64  `form:"pageSize" validate:"omitempty,gte=1,lte=100" json:"pageSize"`
	Channel  string `form:"channel" validate:"omitempty" json:"channel"`
	Topic    string `form:"topic" validate:"omitempty" json:"topic"`
	Status   string `form:"status" validate:"omitempty" json:"status"`
}

type Gateway interface {
	List(context.Context, Query) ([]map[string]any, int64, error)
	Delete(context.Context, string) (int64, error)
}
