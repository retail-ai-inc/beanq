package event

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/event"
)

type Service interface {
	List(context.Context, Query) (Page, error)
	DeadLetters(context.Context, DeadLetterQuery) (Page, error)
	Detail(context.Context, string) (event.Record, error)
	Delete(context.Context, string) (int64, error)
	DeleteDeadLetter(context.Context, string) (int64, error)
	Edit(context.Context, string, string) (int64, error)
}
