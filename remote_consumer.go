package beanq

import (
	"context"
	"errors"

	public "github.com/retail-ai-inc/beanq/v4/internal"
	"github.com/retail-ai-inc/beanq/v4/internal/btype"
)

// ConsumeRemote runs the existing consumer engine synchronously with a remote
// callback. Cancellation relinquishes pending work; the caller owns the Client.
// Unlike Wait, it neither installs signal handlers nor closes the Client.
func (c *Client) ConsumeRemote(ctx context.Context, mode, channel, topic string, handler IConsumeHandle) error {
	if ctx == nil || handler == nil || channel == "" || topic == "" {
		return errors.New("remote consumer requires context, handler and route")
	}
	var kind btype.MoodType
	switch mode {
	case "normal":
		kind = btype.NORMAL
	case "delay":
		kind = btype.DELAY
	case "sequence":
		kind = btype.SEQUENCE_QUEUE
	default:
		return errors.New("unsupported remote consumer mode")
	}
	return c.broker.Consume(ctx, kind, channel, topic, remoteCallback{
		CallbackWithRetry: consumerCallback(handler), ctx: ctx,
	})
}

type remoteCallback struct {
	public.CallbackWithRetry
	ctx context.Context
}

// ConsumerContext opts into remote cancellation and stream ownership renewal.
func (c remoteCallback) ConsumerContext() context.Context { return c.ctx }
