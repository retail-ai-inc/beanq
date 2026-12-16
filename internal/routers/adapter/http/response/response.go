package response

import (
	"errors"
	"net/http"

	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/helper/response"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/infrastructure/persistence/redis"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func Success(w http.ResponseWriter, data any) {
	result, release := response.Get()
	defer release()
	result.Data = data
	_ = result.Json(w, http.StatusOK)
}

// legacyPage preserves the UI's data/rows, total and cursor fields.
// total retains its endpoint-specific meaning until a versioned API migration.
func LegacyPage(field string, data, total any, page int64) map[string]any {
	return map[string]any{field: data, "total": total, "cursor": page}
}

func StorageError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, redisstore.ErrScanBudget) {
		APIError(w, http.StatusServiceUnavailable, berror.InternalServerErrorCode, "Redis inspection exceeds the scan budget")
		return
	}
	if errors.Is(err, mongo.ErrNoDocuments) {
		APIError(w, http.StatusNotFound, berror.MissParameterCode, "record not found")
		return
	}
	logger.Default().ErrorContext(r.Context(), "API storage operation failed", "method", r.Method, "path", r.URL.Path, "error", err)
	APIError(w, http.StatusInternalServerError, berror.InternalServerErrorCode, "unable to complete storage operation")
}
