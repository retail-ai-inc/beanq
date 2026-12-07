package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/retail-ai-inc/beanq/v4/examples/resp/internal/client"
)

// Change mode to "delay" or "sequence" to try the other publishing commands.
const (
	mode     = "normal"
	delay    = 10 * time.Second
	orderKey = "order-123"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	opts := client.DefaultOptions()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	rdb, err := opts.Open(ctx)
	if err != nil {
		return err
	}
	defer rdb.Close()
	for i := 0; i < 3; i++ {
		payload := fmt.Sprintf(`{"order_id":123,"message":%d}`, i)
		args := []any{"BQ.PUBLISH", opts.Channel, opts.Topic, payload}
		switch mode {
		case "normal":
		case "delay":
			args = []any{"BQ.PUBLISHAT", opts.Channel, opts.Topic, time.Now().Add(delay).UnixMilli(), payload}
		case "sequence":
			args = []any{"BQ.PUBLISHSEQ", opts.Channel, opts.Topic, orderKey, payload}
		default:
			return errors.New("mode must be normal, delay or sequence")
		}
		messageID, err := rdb.Do(ctx, args...).Text()
		if err != nil {
			return err // A timeout may occur after enqueueing; do not blindly retry.
		}
		log.Printf("published mode=%s id=%s", mode, messageID)
	}
	return nil
}
