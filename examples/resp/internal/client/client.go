// Package client contains connection settings shared by the RESP examples.
package client

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/redis/go-redis/v9"
)

type Options struct {
	Config, Channel, Topic string
	TLS                    bool
}

// DefaultOptions locates env.json relative to this example, like the other examples.
func DefaultOptions() *Options {
	config := "../env.json"
	if _, file, _, ok := runtime.Caller(0); ok {
		config = filepath.Join(filepath.Dir(file), "..", "..", "env.json")
	}
	return &Options{Config: config, Channel: "aa", Topic: "bb"}
}

func (o *Options) Open(ctx context.Context) (*redis.Client, error) {
	data, err := os.ReadFile(o.Config)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var config struct {
		Redis struct{ Username, Password string }
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if config.Redis.Password == "" {
		return nil, errors.New("redis.password must not be empty")
	}
	opts := &redis.Options{
		Addr: "127.0.0.1:6380", Protocol: 2, DisableIdentity: true,
		// Queue commands are not idempotent. Do not automatically replay them.
		MaxRetries: -1, DialTimeout: 5 * time.Second,
		ReadTimeout: 6 * time.Second, WriteTimeout: 5 * time.Second,
		ContextTimeoutEnabled: true,
		// Authenticate every new connection, explicitly preserving an empty username.
		OnConnect: func(ctx context.Context, conn *redis.Conn) error {
			return conn.Do(ctx, "AUTH", config.Redis.Username, config.Redis.Password).Err()
		},
	}
	if o.TLS {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	rdb := redis.NewClient(opts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("connect to RESP gateway: %w", err)
	}
	return rdb, nil
}
