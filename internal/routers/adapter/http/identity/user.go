package identity

import (
	"net/http"
	"strings"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
	domain "github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
	tokens "github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/auth"
)

type User struct {
	gateway  domain.UserGateway
	ui       ui.Ui
	sessions *tokens.Manager
}

func NewUser(gateway domain.UserGateway, ui ui.Ui, managers ...*tokens.Manager) *User {
	u := &User{gateway: gateway, ui: ui}
	if len(managers) > 0 {
		u.sessions = managers[0]
	} else {
		u.sessions = tokens.NewManager(ui, tokens.NewMemoryBackend())
	}
	return u
}

type UserListDTO struct {
	Page     int64  `json:"page" form:"page" validate:"omitempty,gte=1"`
	PageSize int64  `json:"pageSize" form:"pageSize" validate:"omitempty,gte=1,lte=100"`
	Account  string `json:"account" form:"account" validate:"omitempty,max=128"`
}

func (t *User) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, err := request.ParsePage(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	dto := UserListDTO{
		Page:     page.Page,
		PageSize: page.PageSize,
		Account:  strings.TrimSpace(query.Get("account")),
	}
	if err := request.Validate.Struct(&dto); err != nil {
		reply.BadRequest(w, request.InvalidParameterError)
		return
	}

	data, total, err := t.gateway.List(r.Context(), dto.Account, dto.Page, dto.PageSize)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, reply.LegacyPage("data", data, total, dto.Page))
}

func (t *User) Add(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateUser
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}
	input.Account = strings.TrimSpace(input.Account)
	if input.Account == t.ui.Root.UserName {
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, "account name is reserved")
		return
	}
	if err := bmongo.ValidateNewUser(input.Account, input.Password, input.Type); err != nil {
		reply.BadRequest(w, err)
		return
	}

	if input.Account == "" || (input.Type != "google" && input.Password == "") {
		reply.APIError(w, http.StatusBadRequest, berror.MissParameterCode, "account and password are required")
		return
	}

	if err := t.gateway.Add(r.Context(), input); err != nil {
		reply.StorageError(w, r, err)
		return
	}

	reply.Success(w, nil)
}

func (t *User) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}

	count, err := t.gateway.Delete(r.Context(), id)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "user not found")
		return
	}
	reply.Success(w, nil)
}

func (t *User) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := request.ObjectID(r)
	if err != nil {
		reply.BadRequest(w, err)
		return
	}
	var input domain.EditUser
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}
	if input.Password != nil && *input.Password != "" {
		if err := bmongo.ValidatePassword(*input.Password); err != nil {
			reply.BadRequest(w, err)
			return
		}
	}
	count, err := t.gateway.Edit(r.Context(), id, input)
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	if count == 0 {
		reply.APIError(w, http.StatusNotFound, berror.MissParameterCode, "user not found")
		return
	}
	reply.Success(w, nil)
}

func (t *User) Check(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value(middleware.UserName).(string)
	if !ok || username == "" {
		reply.APIError(w, http.StatusUnauthorized, berror.AuthExpireCode, "unauthorized")
		return
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := request.DecodeRequest(w, r, &input); err != nil {
		reply.BadRequest(w, err)
		return
	}
	pwd := input.Password
	if !allowCredentialAttempt(w, r, t.sessions, username) {
		return
	}

	if pwd == "" {
		reply.APIError(w, http.StatusForbidden, berror.UnauthorizedCode, "incorrect password")
		return
	}
	if username == t.ui.Root.UserName {
		if pwd == t.ui.Root.Password {
			reply.Success(w, nil)
		} else {
			reply.APIError(w, http.StatusForbidden, berror.UnauthorizedCode, "incorrect password")
		}
		return
	}
	if t.gateway == nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "mongo is not configured")
		return
	}
	valid, err := t.gateway.CheckPassword(r.Context(), username, pwd)
	if err != nil {
		reply.APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "unable to verify password")
		return
	}
	if !valid {
		reply.APIError(w, http.StatusForbidden, berror.UnauthorizedCode, "incorrect password")
		return
	}
	reply.Success(w, nil)
}
