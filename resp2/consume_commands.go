package resp2

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (s *Server) consume(args [][]byte, name string, user *credential) reply {
	if name != "BQ.FETCH" {
		if len(args) != 2 || len(args[1]) != 64 {
			return failure("BQ_BAD_REQUEST expected delivery token")
		}
		for _, handler := range user.handlers {
			if handler.update(string(args[1]), name) {
				return reply{'+', "OK"}
			}
		}
		return failure("BQ_STALE delivery is expired, completed or unauthorized")
	}
	if len(args) != 4 && len(args) != 6 {
		return failure("BQ_BAD_REQUEST expected mode channel topic [BLOCK milliseconds]")
	}
	sub := Subscription{Mode: Mode(strings.ToLower(string(args[1]))), Route: Route{string(args[2]), string(args[3])}}
	handler := user.handlers[sub]
	if handler == nil {
		return failure("NOPERM consumer subscription not enabled")
	}
	block := s.config.RequestTimeout
	if len(args) == 6 {
		ms, err := strconv.ParseInt(string(args[5]), 10, 64)
		if !strings.EqualFold(string(args[4]), "BLOCK") || err != nil || ms < 1 || ms > s.config.RequestTimeout.Milliseconds() {
			return failure("BQ_BAD_REQUEST invalid BLOCK duration")
		}
		block = time.Duration(ms) * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(s.ctx, block)
	defer cancel()
	d, err := handler.fetch(ctx)
	if err != nil {
		return reply{'_', ""}
	}
	lease := s.config.DeliveryLease
	if deadline, ok := d.ctx.Deadline(); ok && time.Until(deadline) < lease {
		lease = max(time.Until(deadline), 0)
	}
	// Fixed RESP2 array: token, message ID, binary payload, order key, lease ms.
	fields := []string{d.token, d.message.Id, d.message.Payload, d.message.OrderKey, strconv.FormatInt(lease.Milliseconds(), 10)}
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(fields))
	for _, field := range fields {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(field), field)
	}
	return reply{'*', b.String()}
}
