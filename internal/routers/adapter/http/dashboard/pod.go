package dashboard

import (
	"context"
	"net/http"

	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
)

type PodReader interface {
	Pods(context.Context) ([]string, error)
}

type Pod struct{ source PodReader }

func NewPod(source PodReader) *Pod { return &Pod{source} }
func (t *Pod) List(w http.ResponseWriter, r *http.Request) {
	data, err := t.source.Pods(r.Context())
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, data)
}
