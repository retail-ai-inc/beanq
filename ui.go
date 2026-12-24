package beanq

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/helper/berror"
	"github.com/retail-ai-inc/beanq/v4/helper/bmongo"
	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/adapter/http/router"
	"github.com/retail-ai-inc/beanq/v4/internal/routers/bootstrap"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/fx"
)

const (
	uiQueueReportInterval = 10 * time.Second
	uiReadHeaderTimeout   = 5 * time.Second
	uiReadTimeout         = 15 * time.Second
	uiWriteTimeout        = 15 * time.Second
	uiIdleTimeout         = 30 * time.Second
)

//go:embed ui
var views embed.FS

func (c *Client) ServeHTTP(ctx context.Context) error {
	return c.serveHTTP(ctx)
}

func (c *Client) serveHTTP(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if c == nil || c.broker == nil || c.config == nil {
		return berror.ErrInvalidConfig.WithMessage("ui requires an initialized client")
	}

	if err := c.config.UI.Validate(); err != nil {
		return berror.ErrInvalidConfig.WithMessage(err.Error())
	}
	files, err := staticFileInfo(views)
	if err != nil {
		return err
	}

	client, ok := c.driver.(redis.UniversalClient)
	if !ok || client == nil {
		return berror.ErrUnsupportedBroker.WithMessage("ui requires redis driver")
	}
	addr, err := uiListenAddr(c.config.UI.Port)
	if err != nil {
		return err
	}
	addr = net.JoinHostPort(c.config.UI.Host, strings.TrimPrefix(addr, ":"))
	collection, disconnect, err := c.workflowMongoCollection(ctx)
	if err != nil {
		return err
	}
	// Keep cleanup outside Fx so constructor and graph failures also release the connection.
	defer disconnect()
	deps := bootstrap.Dependencies{
		Assets: views, Modified: files, Redis: client, History: c.historyMongoStore(),
		Workflow: collection, Prefix: c.config.Redis.Prefix, UI: c.config.UI,
		Security: c.config.Security.HTTP,
	}
	return bootstrap.Run(ctx, c.gracefulShutdownTimeout(), bootstrap.Module(deps),
		fx.Provide(func(r *router.Router) *http.Server { return newUIServer(addr, r.Mux) }),
		fx.Invoke(c.registerUIReporter))
}

func (c *Client) registerUIReporter(lc fx.Lifecycle) {
	admin, ok := c.broker.(adminReporter)
	if !ok {
		return
	}
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			var ctx context.Context
			ctx, cancel = context.WithCancel(context.Background()) //nolint:gosec // G118: `cancel` is called by the caller during `shutdown`.
			go func() { defer close(done); runUIQueueReporter(ctx, admin, uiQueueReportInterval) }()
			return nil

		},
		OnStop: func(ctx context.Context) error {
			cancel()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})
}

func runUIQueueReporter(ctx context.Context, admin adminReporter, interval time.Duration) {
	report := func() {
		if err := admin.QueueMessage(ctx); err != nil && !errors.Is(err, context.Canceled) {
			logger.Default().ErrorContext(ctx, "queue report failed", "error", err)
		}
	}

	report()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			report()
		}
	}
}

func (c *Client) historyMongoStore() *bmongo.BMongo {
	config := c.config
	mongoCfg := config.Mongo
	if !config.History.On || mongoCfg == nil {
		return nil
	}

	return bmongo.NewMongo(
		mongoCfg.Host,
		uiMongoPort(mongoCfg.Port),
		mongoCfg.UserName,
		mongoCfg.Password,
		mongoCfg.Database,
		mongoCfg.collectionNames(),
		mongoCfg.ConnectTimeOut,
		mongoCfg.MaxConnectionPoolSize,
		mongoCfg.MaxConnectionLifeTime,
		bmongo.MongoSSLConfig{
			On:     mongoCfg.SSL.On,
			CAFile: mongoCfg.SSL.CAFile,
			Verify: mongoCfg.SSL.Verify,
		},
	)
}

func (c *Client) workflowMongoCollection(ctx context.Context) (*mongo.Collection, func(), error) {
	config := c.config
	mongoCfg := config.Mongo
	if !config.WorkFlow.On || mongoCfg == nil || mongoCfg.Database == "" {
		return nil, func() {}, nil
	}

	opts, err := mongoClientOptions(mongoCfg)
	if err != nil {
		return nil, nil, err
	}

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, nil, err
	}

	disconnect := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), c.gracefulShutdownTimeout())
		defer cancel()
		if err := client.Disconnect(shutdownCtx); err != nil {
			logger.Default().ErrorContext(shutdownCtx, "UI mongo disconnect failed", "error", err)
		}
	}

	collection := client.Database(mongoCfg.Database).Collection(mongoCfg.collectionName("workflow", "workflow_records"))
	return collection, disconnect, nil
}

func newUIServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: uiReadHeaderTimeout,
		ReadTimeout:       uiReadTimeout,
		WriteTimeout:      uiWriteTimeout,
		IdleTimeout:       uiIdleTimeout,
	}
}

func uiListenAddr(port string) (string, error) {
	normalized := strings.TrimPrefix(strings.TrimSpace(port), ":")
	value, err := strconv.Atoi(normalized)
	if err != nil || value < 1 || value > 65535 {
		return "", fmt.Errorf("invalid UI port %q: must be an integer between 1 and 65535", port)
	}
	return fmt.Sprintf(":%d", value), nil
}

func uiMongoPort(port string) string {
	return fmt.Sprintf(":%s", strings.TrimLeft(port, ":"))
}

func staticFileInfo(source fs.FS) (map[string]time.Time, error) {
	uiFS, err := fs.Sub(source, "ui")
	if err != nil {
		return nil, fmt.Errorf("open embedded UI files: %w", err)
	}
	files := make(map[string]time.Time)

	err = fs.WalkDir(uiFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		files["/"+path] = info.ModTime()
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk embedded UI files: %w", err)
	}
	return files, nil
}
