package identity

import (
	"context"

	"github.com/retail-ai-inc/beanq/v4/internal/capture"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type LoginGateway interface {
	CheckUser(context.Context, string, string) (*domain.Principal, error)
	CheckGoogleUser(context.Context, string, string) (*domain.Principal, error)
	ConfigInfo(context.Context) (*capture.Config, error)
}
