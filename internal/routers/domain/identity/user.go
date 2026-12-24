package identity

import "context"

type CreateUser struct {
	GoogleID string `json:"googleId" validate:"required_if=Type google,omitempty,max=255"`
	Account  string `json:"account"`
	Password string `json:"password"`
	Type     string `json:"type"`
	Active   int32  `json:"active"`
	Detail   string `json:"detail"`
	RoleID   string `json:"roleId"`
}

type EditUser struct {
	GoogleID *string `json:"googleId" validate:"omitempty,max=255"`
	Password *string `json:"password"`
	Active   *int32  `json:"active"`
	Type     *string `json:"type"`
	Detail   *string `json:"detail"`
	RoleID   *string `json:"roleId"`
}

type UserGateway interface {
	List(context.Context, string, int64, int64) ([]map[string]any, int64, error)
	Add(context.Context, CreateUser) error
	Edit(context.Context, string, EditUser) (int64, error)
	Delete(context.Context, string) (int64, error)
	CheckPassword(context.Context, string, string) (bool, error)
}
