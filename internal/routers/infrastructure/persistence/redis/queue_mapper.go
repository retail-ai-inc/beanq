package redisstore

import (
	"strconv"
	"strings"

	"github.com/retail-ai-inc/beanq/v4/internal/btype"
)

func partitionedQueueRoute(key, prefix string) (Stream, bool) {
	parts := strings.Split(key, ":")
	marker := -1
	moodType := ""
	for i, part := range parts {
		if i < 3 || i+1 >= len(parts) {
			continue
		}
		switch part {
		case "normal_queue":
			moodType = string(btype.NORMAL)
		case "delay_queue":
			moodType = string(btype.DELAY)
		case "sequence_queue":
			moodType = string(btype.SEQUENCE_QUEUE)
		default:
			continue
		}
		isStream := (part == "normal_queue" || part == "delay_queue") && i+2 == len(parts)
		isScheduler := part == "sequence_queue" && i+3 == len(parts) && parts[i+2] == "scheduler"
		if strings.HasPrefix(parts[i+1], "stream") && (isStream || isScheduler) {
			marker = i
			break
		}
	}
	if marker < 0 || parts[0] != prefix {
		return Stream{}, false
	}
	return Stream{Prefix: prefix, Channel: parts[1], Topic: parts[2], MoodType: moodType, State: "Run"}, true
}

func legacyQueueMoodType(streamType string) string {
	switch streamType {
	case "normal_stream":
		return string(btype.NORMAL)
	case "delay_stream":
		return string(btype.DELAY)
	default:
		return streamType
	}
}

func partitionFromStreamKey(key string) string {
	parts := strings.Split(key, ":")
	for i, part := range parts {
		if (part == "normal_queue" || part == "delay_queue" || part == "sequence_queue") && i+1 < len(parts) {
			return strings.TrimPrefix(parts[i+1], "stream-")
		}
	}
	return "legacy"
}

func CompareStreamID(left, right string) int {
	parse := func(id string) (int64, int64) {
		parts := strings.SplitN(id, "-", 2)
		ms, _ := strconv.ParseInt(parts[0], 10, 64)
		var seq int64
		if len(parts) == 2 {
			seq, _ = strconv.ParseInt(parts[1], 10, 64)
		}
		return ms, seq
	}
	lm, ls := parse(left)
	rm, rs := parse(right)
	if lm < rm || (lm == rm && ls < rs) {
		return -1
	}
	if lm == rm && ls == rs {
		return 0
	}
	return 1
}
