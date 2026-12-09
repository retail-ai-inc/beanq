package routers

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/bgzip"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"go.mongodb.org/mongo-driver/mongo"
)

func RedisRouterList(fs2 fs.FS, modFiles map[string]time.Time, driver any, mgo *bmongo.BMongo,
	workflowCollection *mongo.Collection, prefix string, uiConfig ui.Ui) (*Router, error) {
	client, ok := driver.(redis.UniversalClient)
	if !ok {
		return nil, fmt.Errorf("ui requires redis driver")
	}
	return RouterList(fs2, modFiles, client, mgo, workflowCollection, prefix, uiConfig), nil
}

type EventName struct {
}
type Handles struct {
	schedule  *Schedule
	queue     *Queue
	logs      *Logs
	log       *Log
	redisInfo *RedisInfo
	mongoInfo *MongoInfo
	login     *Login
	client    *Client
	dashboard *Dashboard
	eventLog  *EventLog
	user      *User
	dlq       *Dlq
	workflow  *WorkFlow
	role      *Role
	pod       *Pod
	tenant    *Tenants
}

type Router struct {
	Mux      *http.ServeMux
	store    authorizationStore
	config   ui.Ui
	policies map[string]accessPolicy
}
type HandleFunc func(w http.ResponseWriter, r *http.Request)
type Middleware func(HandleFunc) HandleFunc

func NewRouter() *Router {
	return &Router{Mux: http.NewServeMux(), policies: make(map[string]accessPolicy)}
}

// Unclassified routes are configuration errors, including routes accessed by root.
func (r *Router) HandleFunc(pattern string, handler HandleFunc, middles ...Middleware) {
	panic("route requires an explicit access policy: " + pattern)
}

func (r *Router) Public(pattern string, handler HandleFunc, middles ...Middleware) {
	r.register(pattern, accessPolicy{mode: accessPublic}, handler, middles...)
}
func (r *Router) Account(pattern string, handler HandleFunc, middles ...Middleware) {
	r.register(pattern, accessPolicy{mode: accessAccount}, handler, append([]Middleware{Auth(r.store, r.config)}, middles...)...)
}
func (r *Router) Protected(pattern string, permission Permission, handler HandleFunc, middles ...Middleware) {
	r.register(pattern, accessPolicy{mode: accessPermission, permission: permission}, handler, append([]Middleware{Auth(r.store, r.config)}, middles...)...)
}
func (r *Router) Stream(pattern string, permission Permission, event string, handler HandleFunc, middles ...Middleware) {
	r.register(pattern, accessPolicy{mode: accessPermission, permission: permission}, handler, append([]Middleware{AuthSSE(r.store, r.config, event)}, middles...)...)
}
func (r *Router) register(pattern string, policy accessPolicy, handler HandleFunc, middles ...Middleware) {
	if policy.mode != accessPublic && policy.mode != accessAccount && policy.mode != accessPermission {
		panic("invalid access policy: " + pattern)
	}
	if policy.mode == accessPermission && !validPermission(policy.permission) {
		panic("invalid route permission: " + pattern)
	}
	for i := len(middles) - 1; i >= 0; i-- {
		handler = middles[i](handler)
	}
	handler = HeaderRule()(Recover()(handler))
	r.policies[pattern] = policy
	r.Mux.HandleFunc(pattern, func(w http.ResponseWriter, request *http.Request) {
		ctx := context.WithValue(request.Context(), policyKey{}, policy)
		handler(w, request.WithContext(ctx))
	})
}
func RouterList(fs2 fs.FS,
	modFiles map[string]time.Time,
	client redis.UniversalClient,
	mgo *bmongo.BMongo,
	workflowCollection *mongo.Collection,
	prefix string, ui ui.Ui) *Router {

	hdls := Handles{
		schedule:  NewSchedule(client, prefix),
		queue:     NewQueue(client, prefix),
		logs:      NewLogs(client, prefix),
		log:       NewLog(client, mgo, prefix),
		redisInfo: NewRedisInfo(client, prefix, mgo),
		mongoInfo: NewMongoInfo(mgo),
		login:     NewLogin(client, mgo, prefix, ui),
		client:    NewClient(client, prefix),
		dashboard: NewDashboard(client, mgo, prefix),
		eventLog:  NewEventLog(client, mgo, prefix),
		user:      NewUser(client, mgo, prefix, ui),
		dlq:       NewDlq(client, mgo, prefix),
		workflow:  NewWorkFlow(workflowCollection),
		role:      NewRole(mgo),
		pod:       NewPod(client, mgo, prefix),
		tenant:    NewTenants(mgo),
	}

	router := NewRouter()
	if mgo != nil {
		router.store = mgo
	}
	router.config = ui
	uiFS, uiFSErr := fs.Sub(fs2, "ui")
	var staticHandler http.Handler
	if uiFSErr == nil {
		staticHandler = http.FileServer(http.FS(uiFS))
	}
	serveStatic := func(w http.ResponseWriter, r *http.Request) {
		if uiFSErr != nil {
			http.Error(w, "static files error", http.StatusInternalServerError)
			return
		}

		assetPath := r.URL.Path
		if assetPath == "/" {
			assetPath = "/index.html"
		}
		_, err := fs.Stat(uiFS, strings.TrimLeft(assetPath, "/"))
		if err != nil {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		modTime, ok := modFiles[assetPath]
		if !ok {
			http.Error(w, "static file metadata missing", http.StatusInternalServerError)
			return
		}
		lastModified := modTime.UTC().Format(http.TimeFormat)
		etag := fmt.Sprintf("\"%d\"", modTime.UnixNano())
		w.Header().Set("Last-Modified", lastModified)
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if assetPath == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600, must-revalidate")
		}

		if ifNoneMatch := r.Header.Get("If-None-Match"); ifNoneMatch != "" {
			if ifNoneMatch == etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		} else if ifModifiedSince := r.Header.Get("If-Modified-Since"); ifModifiedSince != "" {
			ifModifiedSinceTime, err := http.ParseTime(ifModifiedSince)
			if err == nil && !modTime.After(ifModifiedSinceTime.Add(time.Second)) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}

		extension := strings.ToLower(path.Ext(assetPath))
		if !bgzip.MatchGzipEncoding(r) || (extension != ".js" && extension != ".vue") {
			staticHandler.ServeHTTP(w, r)
			return
		}

		gz, err := bgzip.NewGzipResponseWriter(w)
		if err != nil {
			http.Error(w, "gzip initialization error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Vary", "Accept-Encoding")
		defer gz.Close()

		staticHandler.ServeHTTP(gz, r)
	}
	router.Public("GET /", serveStatic)
	router.Public("GET /src/layout/main.vue", serveStatic)
	router.Public("GET /src/pages/login.vue", serveStatic)
	router.Account("GET /src/{path...}", serveStatic)

	router.Public("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("pong"))
	}, HeaderRule())
	router.Public("POST /api/v1/auth/login", hdls.login.Login)
	router.Public("POST /api/v1/auth/logout", hdls.login.Logout)
	router.Account("GET /api/v1/auth/me", router.sessionInfo)
	router.Public("GET /api/v1/auth/google", hdls.login.GoogleLogin)
	router.Public("GET /api/v1/auth/google/callback", hdls.login.GoogleCallBack)
	router.Public("GET /api/v1/auth/google/config", hdls.login.LoginAllowGoogle, requireMongo(mgo))
	// Compatibility endpoint used by UI clients released before the /api/v1 migration.
	router.Public("GET /login/allowGoogle", hdls.login.LoginAllowGoogle, requireMongo(mgo))

	router.Protected("GET /api/v1/schedules", PermissionSchedule, hdls.schedule.List)
	router.Protected("GET /api/v1/queues", PermissionQueue, hdls.queue.List)
	router.Stream("GET /api/v1/queues/{id}/stream", PermissionQueue, "queue_detail", hdls.queue.Detail)
	router.Protected("GET /api/v1/logs", PermissionRedisLogRead, hdls.logs.List)
	router.Protected("GET /api/v1/logs/{id}", PermissionRedisLogRead, pathQuery(hdls.log.List, "id"))
	router.Protected("DELETE /api/v1/logs/{id}", PermissionRedisLogDelete, pathQuery(hdls.log.Delete, "score"))
	router.Protected("POST /api/v1/logs/{id}/retry", PermissionRedisLogRetry, jsonForm(hdls.log.Retry, "id"))
	router.Protected("GET /api/v1/operation-logs", PermissionOperationRead, hdls.log.OptLogs, requireMongo(mgo))
	router.Protected("DELETE /api/v1/operation-logs/{id}", PermissionOperationDelete, pathQuery(hdls.log.DelOptLog, "id"), requireMongo(mgo))
	router.Protected("GET /api/v1/workflow-logs", PermissionWorkflowRead, hdls.log.WorkFlowLogs, requireMongo(mgo))
	router.Stream("GET /api/v1/redis/info/stream", PermissionRedisInfo, "redis_info", hdls.redisInfo.Info)
	router.Stream("GET /api/v1/redis/monitor/stream", PermissionRedisMonitor, "redis_monitor", hdls.redisInfo.Monitor)
	router.Protected("GET /api/v1/redis/keys", PermissionRedisKeyRead, hdls.redisInfo.Keys)
	router.Protected("DELETE /api/v1/redis/keys/{key}", PermissionRedisKeyDelete, hdls.redisInfo.DeleteKey)
	router.Protected("GET /api/v1/config", PermissionConfig, hdls.redisInfo.ConfigInfo, requireMongo(mgo))
	router.Protected("PUT /api/v1/config", PermissionConfig, hdls.redisInfo.Config, requireMongo(mgo))
	router.Protected("POST /api/v1/notifications/test", PermissionConfig, hdls.login.TestNotify)
	router.Protected("GET /api/v1/clients", PermissionRedisInfo, hdls.client.List)
	router.Protected("GET /api/v1/dashboard", PermissionHome, hdls.dashboard.Total, requireMongo(mgo))
	router.Protected("GET /api/v1/dashboard/metrics", PermissionHome, hdls.dashboard.Metrics)
	router.Stream("GET /api/v1/dashboard/stream", PermissionHome, "dashboard", hdls.dashboard.Info)
	router.Stream("GET /api/v1/dashboard/pods/stream", PermissionHome, "pods", hdls.dashboard.Pods)
	router.Protected("GET /api/v1/nodes", PermissionRedisInfo, hdls.dashboard.Nodes)

	router.Stream("GET /api/v1/events", PermissionEventRead, "event_log", hdls.eventLog.List, requireMongo(mgo))
	router.Protected("GET /api/v1/events/{id}", PermissionEventRead, pathQuery(hdls.eventLog.Detail, "id"), requireMongo(mgo))
	router.Protected("DELETE /api/v1/events/{id}", PermissionEventDelete, jsonForm(hdls.eventLog.Delete, "id"), requireMongo(mgo))
	router.Protected("PATCH /api/v1/events/{id}", PermissionEventEdit, jsonForm(hdls.eventLog.Edit, "id"), requireMongo(mgo))
	router.Protected("POST /api/v1/events/{id}/retry", PermissionEventRetry, jsonForm(hdls.eventLog.Retry, "id"), requireMongo(mgo))
	router.Protected("GET /api/v1/dead-letters", PermissionDLQRead, hdls.dlq.List, requireMongo(mgo))
	router.Protected("DELETE /api/v1/dead-letters/{id}", PermissionDLQDelete, jsonForm(hdls.dlq.Delete, "id"), requireMongo(mgo))
	router.Protected("POST /api/v1/dead-letters/{id}/retry", PermissionDLQRetry, jsonForm(hdls.dlq.Retry, "uniqueId"), requireMongo(mgo))
	router.Protected("GET /api/v1/workflows", PermissionWorkflowRead, hdls.workflow.List)
	router.Protected("DELETE /api/v1/workflows/{id}", PermissionWorkflowDelete, jsonForm(hdls.workflow.Delete, "id"))
	router.Protected("GET /api/v1/users", PermissionUserRead, hdls.user.List, requireMongo(mgo))
	router.Protected("POST /api/v1/users", PermissionUserAdd, hdls.user.Add, requireMongo(mgo))
	router.Protected("PATCH /api/v1/users/{id}", PermissionUserEdit, hdls.user.Edit, requireMongo(mgo))
	router.Protected("DELETE /api/v1/users/{id}", PermissionUserDelete, hdls.user.Delete, requireMongo(mgo))
	router.Account("POST /api/v1/users/check-password", hdls.user.Check, requireMongo(mgo))
	router.Protected("GET /api/v1/roles", PermissionRoleRead, hdls.role.List, requireMongo(mgo))
	router.Protected("POST /api/v1/roles", PermissionRoleAdd, hdls.role.Add, requireMongo(mgo))
	router.Protected("PATCH /api/v1/roles/{id}", PermissionRoleEdit, hdls.role.Edit, requireMongo(mgo))
	router.Protected("DELETE /api/v1/roles/{id}", PermissionRoleDelete, hdls.role.Delete, requireMongo(mgo))
	router.Protected("GET /api/v1/pods", PermissionHome, hdls.pod.List)
	router.Protected("GET /api/v1/mongo", PermissionMongoInfo, hdls.mongoInfo.Detail, requireMongo(mgo))
	router.Protected("GET /api/v1/tenants", PermissionTenantRead, hdls.tenant.List, requireMongo(mgo))
	router.Protected("GET /api/v1/tenants/{id}", PermissionTenantRead, hdls.tenant.Get, requireMongo(mgo))
	router.Protected("POST /api/v1/tenants", PermissionTenantAdd, hdls.tenant.Add, requireMongo(mgo))
	router.Protected("PATCH /api/v1/tenants/{id}", PermissionTenantEdit, hdls.tenant.Edit, requireMongo(mgo))
	router.Protected("DELETE /api/v1/tenants/{id}", PermissionTenantDelete, hdls.tenant.Delete, requireMongo(mgo))

	return router
}
