package administration

import (
	identityhttp "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/identity"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/middleware"
	routing "github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/domain/identity"
)

func InfrastructureRoutes(redisInfo *RedisInfo, login *identityhttp.Login, client *Client, mongoInfo *MongoInfo) routing.RouteGroup {
	return func(router *routing.Router) {
		router.Stream("GET /api/v1/redis/info/stream", identity.PermissionRedisInfo, "redis_info", redisInfo.Info)
		router.Stream("GET /api/v1/redis/monitor/stream", identity.PermissionRedisMonitor, "redis_monitor", redisInfo.Monitor)
		router.Protected("GET /api/v1/redis/keys", identity.PermissionRedisKeyRead, redisInfo.Keys)
		router.Protected("DELETE /api/v1/redis/keys/{key}", identity.PermissionRedisKeyDelete, redisInfo.DeleteKey)
		router.Protected("GET /api/v1/config", identity.PermissionConfig, redisInfo.ConfigInfo, middleware.RequireStorage(redisInfo.config != nil))
		router.Protected("PUT /api/v1/config", identity.PermissionConfig, redisInfo.Config, middleware.RequireStorage(redisInfo.config != nil))
		router.Protected("POST /api/v1/notifications/test", identity.PermissionConfig, login.TestNotify)
		router.Protected("GET /api/v1/clients", identity.PermissionRedisInfo, client.List)
		router.Protected("GET /api/v1/mongo", identity.PermissionMongoInfo, mongoInfo.Detail, middleware.RequireStorage(mongoInfo.mgo != nil))
	}
}
