package identity

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/internal/capture"
)

type LoginGateway interface {
	CheckUser(context.Context, string, string) ([]int, error)
	CheckGoogleUser(context.Context, string) error
	ConfigInfo(context.Context) (*capture.Config, error)
}
