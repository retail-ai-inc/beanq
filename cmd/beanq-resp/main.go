// beanq-resp is a standalone RESP2 queue gateway. Backend configuration is
// loaded through Beanq's existing loader, including Redis credentials.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	beanq "github.com/retail-ai-inc/beanq/v4"
	"github.com/retail-ai-inc/beanq/v4/helper/logger"
	"github.com/retail-ai-inc/beanq/v4/resp2"
)

func main() {
	if err := run(); err != nil {
		logger.New().With("error", err).Error("RESP2 gateway failed")
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("beanq-resp", flag.ContinueOnError)
	addr := fs.String("listen", "127.0.0.1:6380", "RESP2 listen address")
	configPath := fs.String("config-path", ".", "Beanq configuration directory")
	configName := fs.String("config-name", "env", "Beanq configuration basename")
	configType := fs.String("config-type", "json", "Beanq configuration format")
	routes := fs.String("routes", "", "allowed channel/topic pairs, separated by commas")
	consume := fs.String("consume", "", "enabled mode:channel/topic subscriptions, separated by commas")
	certFile := fs.String("tls-cert", "", "TLS certificate file")
	keyFile := fs.String("tls-key", "", "TLS private key file")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	var allowed []resp2.Route
	for _, value := range strings.Split(*routes, ",") {
		channel, topic, ok := strings.Cut(strings.TrimSpace(value), "/")
		if !ok || channel == "" || topic == "" {
			return errors.New("routes must contain channel/topic pairs")
		}
		allowed = append(allowed, resp2.Route{Channel: channel, Topic: topic})
	}
	var tlsConfig *tls.Config
	if *certFile != "" || *keyFile != "" {
		cert, err := tls.LoadX509KeyPair(*certFile, *keyFile)
		if err != nil {
			return fmt.Errorf("load TLS: %w", err)
		}
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
	}
	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if tlsConfig == nil && (ip == nil || !ip.IsLoopback()) {
		return errors.New("non-loopback listeners require TLS")
	}
	cfg, err := beanq.LoadConfig(*configPath, *configType, *configName)
	if err != nil {
		return err
	}
	if cfg.Redis.Password == "" {
		return errors.New("redis.password is required for RESP2 authentication")
	}
	username := cfg.Redis.Username
	client := beanq.New(cfg)
	defer func() {
		if err := client.Close(); err != nil {
			logger.New().With("error", err).Error("close Beanq client failed")
		}
	}()
	publisher, err := resp2.NewBeanqPublisher(client)
	if err != nil {
		return err
	}
	consumer, err := resp2.NewBeanqConsumer(client)
	if err != nil {
		return err
	}
	var subscriptions []resp2.Subscription
	if *consume != "" {
		for _, value := range strings.Split(*consume, ",") {
			mode, route, ok := strings.Cut(strings.TrimSpace(value), ":")
			channel, topic, routeOK := strings.Cut(route, "/")
			if !ok || !routeOK {
				return errors.New("consume must contain mode:channel/topic subscriptions")
			}
			subscriptions = append(subscriptions, resp2.Subscription{Mode: resp2.Mode(mode), Route: resp2.Route{Channel: channel, Topic: topic}})
		}
	}
	server, err := resp2.New(resp2.Config{
		Users:   []resp2.User{{Username: username, Password: cfg.Redis.Password, Routes: allowed, Publisher: publisher, Consumer: consumer, Subscriptions: subscriptions}},
		OnError: func(err error) { logger.New().With("error", err).Error("queue operation failed") },
	})
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	if tlsConfig != nil {
		listener = tls.NewListener(listener, tlsConfig)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	logger.New().With("addr", listener.Addr().String()).Info("RESP2 listening")
	select {
	case err = <-done:
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return errors.Join(err, server.Shutdown(shutdownCtx))
}
