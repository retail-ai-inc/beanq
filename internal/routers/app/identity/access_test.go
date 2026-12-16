package identity

import (
	"context"
	"errors"
	"testing"

	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func TestRequireDeclaredPermission(t *testing.T) {
	invalid := domain.Permission(999)
	if _, err := Authorize(context.Background(), nil, "root", "root", &invalid); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	if _, err := Authorize(context.Background(), nil, "", "", nil); !errors.Is(err, ErrStorage) {
		t.Fatal(err)
	}
}
