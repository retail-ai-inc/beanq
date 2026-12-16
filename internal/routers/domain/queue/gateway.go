package queue

import "context"

type Gateway interface {
	List(context.Context) (List, error)
	Schedules(context.Context) (List, error)
	Messages(context.Context, Route, int) ([]Message, error)
}
