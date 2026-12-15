package queue

import "context"

type Service interface {
	List(context.Context) (List, error)
	Schedules(context.Context) (List, error)
	Detail(context.Context, DetailQuery) ([]Message, error)
}
