//go:build integration || ci

package beanq

import (
	"net"
	"net/url"
	"os"
	"testing"
)

func integrationConfig(t *testing.T) (*BeanqConfig, error) {
	t.Helper()
	cfg, err := NewConfig("./", "json", "env.testing")
	if err != nil {
		return nil, err
	}
	if address := os.Getenv("BEANQ_TEST_REDIS_ADDR"); address != "" {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		cfg.Redis.Host, cfg.Redis.Port = host, port
	}
	if uri := os.Getenv("BEANQ_TEST_MONGO_URI"); uri != "" {
		endpoint, err := url.Parse(uri)
		if err != nil {
			return nil, err
		}
		cfg.Mongo.Host, cfg.Mongo.Port = endpoint.Hostname(), endpoint.Port()
	}
	return cfg, nil
}
