package administration

import (
	"context"
	"net/http"

	reply "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/response"
)

type MongoGateway interface {
	Collections(context.Context) (any, error)
}

type MongoInfo struct {
	mgo MongoGateway
}

func NewMongoInfo(mgo MongoGateway) *MongoInfo {
	return &MongoInfo{mgo: mgo}
}

func (m *MongoInfo) Detail(w http.ResponseWriter, r *http.Request) {
	stats, err := m.mgo.Collections(r.Context())
	if err != nil {
		reply.StorageError(w, r, err)
		return
	}
	reply.Success(w, stats)
}
