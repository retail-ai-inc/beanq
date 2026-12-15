package identity

import (
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type Role struct {
	gateway domain.RoleGateway
}

func NewRole(mongo domain.RoleGateway) *Role {
	return &Role{gateway: mongo}
}

func (t *Role) List(w http.ResponseWriter, r *http.Request) {
	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := request.Pager{
		Page:     page.Page,
		PageSize: page.PageSize,
	}
	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	data, total, err := t.gateway.List(r.Context(), dto.Page, dto.PageSize)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", data, total, dto.Page))
}

func (t *Role) Add(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateRole
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}

	if input.Name == "" {
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, "missing name")
		return
	}
	if err := t.gateway.Add(r.Context(), input); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Role) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}

	if _, err := t.gateway.Delete(r.Context(), id); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Role) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	var input domain.EditRole
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}

	if _, err := t.gateway.Edit(r.Context(), id, input); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}
