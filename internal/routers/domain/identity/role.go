package identity

import "context"

type CreateRole struct {
	Name  string `json:"name"`
	Roles []int  `json:"roles"`
}

type EditRole struct {
	Roles  []int  `json:"roles"`
	Detail string `json:"detail"`
}

type RoleGateway interface {
	List(context.Context, int64, int64) ([]map[string]any, int64, error)
	Add(context.Context, CreateRole) error
	Edit(context.Context, string, EditRole) (int64, error)
	Delete(context.Context, string) (int64, error)
}
