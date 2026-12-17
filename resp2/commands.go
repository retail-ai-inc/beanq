package resp2

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

func (s *Server) dispatch(args [][]byte, user **credential) (reply, bool) {
	if !s.allow() {
		return failure("BQ_BUSY request rate exceeded"), true
	}
	name := strings.ToUpper(string(args[0]))
	if name == "QUIT" && len(args) == 1 {
		return reply{'+', "OK"}, true
	}
	if name == "AUTH" {
		*user = nil // A failed reauthentication must never retain old permissions.
		var username, password []byte
		switch len(args) {
		case 2:
			username, password = []byte("default"), args[1]
		case 3:
			username, password = args[1], args[2]
		default:
			return failure("ERR wrong number of arguments for AUTH"), true
		}
		*user = s.authenticate(username, password)
		if *user == nil {
			return failure("WRONGPASS invalid credentials"), true
		}
		return reply{'+', "OK"}, false
	}
	if *user == nil {
		return failure("NOAUTH authentication required"), false
	}
	switch name {
	case "PING":
		if len(args) == 1 {
			return reply{'+', "PONG"}, false
		}
		if len(args) == 2 {
			return reply{'$', string(args[1])}, false
		}
	case "SELECT":
		if len(args) == 2 && string(args[1]) == "0" {
			return reply{'+', "OK"}, false
		}
		return failure("ERR only database 0 is supported"), false
	case "CLIENT":
		if len(args) >= 2 {
			sub := strings.ToUpper(string(args[1]))
			if (sub == "SETNAME" && len(args) == 3) || (sub == "SETINFO" && len(args) == 4 && (strings.EqualFold(string(args[2]), "LIB-NAME") || strings.EqualFold(string(args[2]), "LIB-VER"))) {
				return reply{'+', "OK"}, false
			}
		}
		return failure("ERR unsupported CLIENT command"), false
	case "HELLO":
		return failure("NOPROTO use RESP2 without HELLO"), false
	case "BQ.PUBLISH", "BQ.PUBLISHAT", "BQ.PUBLISHSEQ":
		return s.publish(args, name, *user), false
	case "BQ.FETCH", "BQ.ACK", "BQ.NACK", "BQ.TOUCH":
		return s.consume(args, name, *user), false
	default:
		return failure("ERR unsupported command"), false
	}
	return failure("ERR wrong number of arguments"), false
}

func parsePublish(args [][]byte, name string) (PublishRequest, error) {
	req := PublishRequest{Mode: Normal}
	payloadIndex := 3
	if name != "BQ.PUBLISH" {
		payloadIndex = 4
	}
	if len(args) <= payloadIndex {
		return req, errors.New("missing arguments")
	}
	req.Channel, req.Topic = string(args[1]), string(args[2])
	if req.Channel == "" || req.Topic == "" || len(req.Channel) > 256 || len(req.Topic) > 256 {
		return req, errors.New("invalid route")
	}
	switch name {
	case "BQ.PUBLISHAT":
		req.Mode = Delay
		ms, err := strconv.ParseInt(string(args[3]), 10, 64)
		// Restrict dates to the positive Unix-millisecond range through year 9999.
		if err != nil || ms < 0 || ms > 253402300799999 {
			return req, errors.New("invalid timestamp")
		}
		req.ExecuteAt = time.UnixMilli(ms)
	case "BQ.PUBLISHSEQ":
		req.Mode, req.OrderKey = Sequence, string(args[3])
		if req.OrderKey == "" || len(req.OrderKey) > 1024 {
			return req, errors.New("invalid order key")
		}
	}
	req.Payload = args[payloadIndex]
	seen := make(set[string])
	for i := payloadIndex + 1; i < len(args); i += 2 {
		if i+1 >= len(args) {
			return req, errors.New("missing option value")
		}
		option := strings.ToUpper(string(args[i]))
		if seen.Has(option) {
			return req, errors.New("duplicate option")
		}
		seen.Add(option)
		switch option {
		case "ID":
			req.ID = string(args[i+1])
			if req.ID == "" || len(req.ID) > 256 {
				return req, errors.New("invalid ID")
			}
		case "PRIORITY":
			n, err := strconv.Atoi(string(args[i+1]))
			if req.Mode != Delay || err != nil || n < 0 || n > 999 {
				return req, errors.New("invalid priority")
			}
			req.Priority = n
		default:
			return req, errors.New("unknown option")
		}
	}
	return req, nil
}

func (s *Server) publish(args [][]byte, name string, user *credential) reply {
	if user.publisher == nil {
		return failure("NOPERM publishing is disabled")
	}
	req, err := parsePublish(args, name)
	if err != nil {
		return failure("BQ_BAD_REQUEST " + err.Error())
	}
	if len(req.Payload) > s.config.MaxPayloadBytes {
		return failure("BQ_TOO_LARGE payload exceeds limit")
	}
	if !user.routes.Has(Route{req.Channel, req.Topic}) {
		return failure("NOPERM queue access denied")
	}
	ctx, cancel := context.WithTimeout(s.ctx, s.config.RequestTimeout)
	defer cancel()
	id, err := user.publisher.Publish(ctx, req)
	if err != nil {
		if s.config.OnError != nil {
			s.config.OnError(err)
		}
		// Even a non-timeout transport failure may follow a successful write.
		return failure("BQ_UNKNOWN publish outcome unknown; retry may duplicate")
	}
	return reply{'$', id}
}
