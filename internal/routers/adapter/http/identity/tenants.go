package identity

import (
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

type Tenants struct {
	gateway domain.TenantGateway
}

func NewTenants(gateway domain.TenantGateway) *Tenants {
	return &Tenants{gateway: gateway}
}

func (t *Tenants) List(w http.ResponseWriter, r *http.Request) {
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
	reply.Success(w, reply.LegacyPage("rows", data, total, dto.Page))
}

func (t *Tenants) Add(w http.ResponseWriter, r *http.Request) {
	tenant := domain.Tenant{}
	if err := request.DecodeJSONBody(w, r, &tenant, false); err != nil {
		reply.BadRequest(w, err)
		return
	}

	id, err := t.gateway.Add(r.Context(), tenant)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, map[string]string{"id": id})
}

func (t *Tenants) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	if err := t.gateway.Delete(r.Context(), id); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Tenants) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}

	tenant := domain.Tenant{}
	if err := request.DecodeJSONBody(w, r, &tenant, false); err != nil {
		reply.BadRequest(w, err)
		return
	}
	if err := t.gateway.Edit(r.Context(), id, tenant); err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, nil)
}

func (t *Tenants) Get(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	tenant, err := t.gateway.Get(r.Context(), id)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, tenant)
}
