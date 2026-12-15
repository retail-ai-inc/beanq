package publisher

import "context"

type Queue interface {
	Publish(ctx context.Context, data map[string]any) error
}
