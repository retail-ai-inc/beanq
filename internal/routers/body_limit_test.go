package routers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
)

func TestJSONHandlersRejectOversizedBodies(t *testing.T) {
	large := strings.Repeat("a", maxRequestBody)
	cases := []struct {
		name    string
		handler HandleFunc
		body    string
	}{
		{"config", (&RedisInfo{mgo: &bmongo.BMongo{}}).Config, `{"google":{"clientId":"` + large + `"}}`},
		{"notification", (&Login{}).TestNotify, `{"smtp":{"host":"` + large + `"}}`},
		{"tenant-add", (&Tenants{}).Add, `{"code":"` + large + `"}`},
		{"tenant-edit", (&Tenants{}).Edit, `{"code":"` + large + `"}`},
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
		{"at-limit", `{"value":"` + strings.Repeat("a", maxRequestBody-len(`{"value":""}`)) + `"}`, false},
		{"trailing-whitespace", `{}` + strings.Repeat(" ", maxRequestBody), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input struct {
				Value string `json:"value"`
			}
			recorder := httptest.NewRecorder()
			err := decodeJSON(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", strings.NewReader(tc.body)), &input)
			if tc.tooLarge {
				if err == nil {
					t.Fatal("oversized body accepted")
				}
				writeBadRequest(recorder, err)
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
	if err := decodeJSONBody(httptest.NewRecorder(), req, &input, false); err != nil {
		t.Fatal(err)
	}
	if input.Value != "ok" {
		t.Fatal(input.Value)
	}
}
