package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/retail-ai-inc/beanq/v4/examples/resp/internal/client"
)

// Change these values to try other modes, slow processing, or NACK.
const (
	mode            = "normal"
	processingTime  = time.Second
	simulateFailure = false
)

func main() {
	if err := run(); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run() error {
	opts := client.DefaultOptions()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rdb, err := opts.Open(ctx)
	if err != nil {
		return err
	}
	defer rdb.Close()
	for ctx.Err() == nil {
		fields, err := rdb.Do(ctx, "BQ.FETCH", mode, opts.Channel, opts.Topic, "BLOCK", 1000).StringSlice()
		if errors.Is(err, redis.Nil) {
			continue // No message within the blocking interval.
		}
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		if len(fields) != 5 {
			return errors.New("unexpected FETCH response")
		}
		leaseMS, err := strconv.ParseInt(fields[4], 10, 64)
		// Bound the value before converting milliseconds into time.Duration.
		if err != nil || leaseMS < 3 || leaseMS > int64((24*time.Hour)/time.Millisecond) {
			return errors.New("invalid or expired delivery lease")
		}
		log.Printf("received id=%s order_key=%s payload=%s", fields[1], fields[3], fields[2])
		if err := handle(ctx, rdb, fields[0], time.Duration(leaseMS)*time.Millisecond, processingTime, simulateFailure); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func handle(ctx context.Context, rdb *redis.Client, token string, lease, work time.Duration, fail bool) error {
	heartbeat := time.NewTicker(lease / 3)
	defer heartbeat.Stop()
	// Replace this timer with business processing that observes cancellation.
	completed := time.NewTimer(work)
	defer completed.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err() // Leave unfinished work for the gateway recovery path.
		case <-heartbeat.C:
			touchCtx, cancel := context.WithTimeout(ctx, min(lease/3, 5*time.Second))
			err := rdb.Do(touchCtx, "BQ.TOUCH", token).Err()
			cancel()
			if err != nil {
				return fmt.Errorf("touch (stop processing this delivery): %w", err)
			}
		case <-completed.C:
			command := "BQ.ACK"
			if fail {
				command = "BQ.NACK"
			}
			if err := rdb.Do(ctx, command, token).Err(); err != nil {
				// The outcome is unknown on network failure. Never follow ACK with NACK.
				return fmt.Errorf("%s: %w", command, err)
			}
			log.Printf("%s accepted by gateway", command)
			return nil
		}
	}
}
