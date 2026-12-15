package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	adminhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/administration"
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/request"
	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
)

func TestJSONHandlersRejectOversizedBodies(t *testing.T) {
	large := strings.Repeat("a", request.MaxRequestBody)
	cases := []struct {
		name    string
		handler middleware.HandleFunc
		body    string
	}{
		{"config", adminhttp.NewRedisInfo(nil, &bmongo.BMongo{}).Config, `{"google":{"clientId":"` + large + `"}}`},
		{"notification", (&identityhttp.Login{}).TestNotify, `{"smtp":{"host":"` + large + `"}}`},
		{"tenant-add", (&identityhttp.Tenants{}).Add, `{"code":"` + large + `"}`},
		{"tenant-edit", (&identityhttp.Tenants{}).Edit, `{"code":"` + large + `"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(tc.body))
			request.SetPathValue("id", "tenant-id")
			// Exercise chunked/unknown-length bodies as well as Content-Length bodies.
			request.ContentLength = -1
			recorder := httptest.NewRecorder()
			tc.handler(recorder, request)
			if recorder.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestDecodeJSONBodyBoundaryAndTrailingData(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		tooLarge   bool
	}{
		{"at-limit", `{"value":"` + strings.Repeat("a", request.MaxRequestBody-len(`{"value":""}`)) + `"}`, false},
		{"trailing-whitespace", `{}` + strings.Repeat(" ", request.MaxRequestBody), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input struct {
				Value string `json:"value"`
			}
			recorder := httptest.NewRecorder()
			err := request.DecodeJSON(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(tc.body)), &input)
			if tc.tooLarge {
				if err == nil {
					t.Fatal("oversized body accepted")
				}
				reply.BadRequest(recorder, err)
				if recorder.Code != http.StatusRequestEntityTooLarge {
					t.Fatalf("status=%d", recorder.Code)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLimitedJSONPreservesLegacyUnknownFields(t *testing.T) {
	var input struct{ Value string }
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(`{"Value":"ok","legacyField":true}`))
	if err := request.DecodeJSONBody(httptest.NewRecorder(), req, &input, false); err != nil {
		t.Fatal(err)
	}
	if input.Value != "ok" {
		t.Fatal(input.Value)
	}
}
