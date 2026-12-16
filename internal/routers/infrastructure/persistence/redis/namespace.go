package redisstore

import "strings"

// Empty prefix is the explicit legacy full-database administration mode.
func OwnsRedisKey(key, prefix string) bool {
	return key != "" && (prefix == "" || strings.HasPrefix(key, prefix+":"))
}

func RedisGlobLiteral(value string) string {
	return strings.NewReplacer("\\", "\\\\", "*", "\\*", "?", "\\?", "[", "\\[", "]", "\\]").Replace(value)
}

func RedisKeyPattern(prefix, pattern string) string {
	if pattern == "" {
		pattern = "*"
	}
	if prefix == "" {
		return pattern
	}
	namespace := prefix + ":"
	if strings.HasPrefix(pattern, namespace) {
		pattern = strings.TrimPrefix(pattern, namespace)
	}
	return RedisGlobLiteral(namespace) + pattern
}
