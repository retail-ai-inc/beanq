package event

import "context"

type Gateway interface {
	List(context.Context, Filter, int64, int64) ([]Record, float64, error)
	Detail(context.Context, string, string) (Record, error)
	Delete(context.Context, string, string) (int64, error)
	Edit(context.Context, string, string, string) (int64, error)
}

type RetryGateway interface {
	Find(context.Context, string, string) (map[string]any, error)
	Claim(context.Context, string, string, string) (map[string]any, error)
	EventRetryCheck(context.Context, string) (bool, error)
	ReleaseEventRetry(context.Context, string, string, string) error
	CompleteEventRetry(context.Context, string, string, string) error
}
