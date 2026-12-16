package administration

import (
	"context"
	"net/http"

	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
)

type ClientReader interface {
	Clients(context.Context, string) ([]map[string]any, error)
}

type Client struct{ source ClientReader }

func NewClient(source ClientReader) *Client { return &Client{source} }
func (t *Client) List(w http.ResponseWriter, r *http.Request) {
	data, err := t.source.Clients(r.Context(), r.Header.Get("nodeId"))
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}
