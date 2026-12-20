package utils

import (
	"net/url"
	"strconv"
	"strings"
)

// Integer defines a type constraint matching any signed or unsigned integer type.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// ParseQueryInt parses an integer value from url.Values by key.
// Returns the parsed integer if present and valid; otherwise returns defaultVal (or zero if omitted).
func ParseQueryInt[T Integer](q url.Values, key string, defaultVal ...T) T {
	val := strings.TrimSpace(q.Get(key))
	if val == "" {
		if len(defaultVal) > 0 {
			return defaultVal[0]
		}
		var zero T
		return zero
	}

	v, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		if len(defaultVal) > 0 {
			return defaultVal[0]
		}
		var zero T
		return zero
	}

	return T(v)
}

// ParsePositiveQueryIntPtr parses a positive integer query param into a typed pointer.
// Returns nil if missing, invalid, <= 0, or out of range for T.
func ParsePositiveQueryIntPtr[T ~int16 | ~int32 | ~int64](q url.Values, key string) *T {
	val := strings.TrimSpace(q.Get(key))
	if val == "" {
		return nil
	}

	var out T
	bitSize := 64
	switch any(out).(type) {
	case int16:
		bitSize = 16
	case int32:
		bitSize = 32
	}

	v, err := strconv.ParseInt(val, 10, bitSize)
	if err != nil || v <= 0 {
		return nil
	}

	out = T(v)
	return &out
}

// ParseCommaSeparatedStrings splits a comma-separated string into trimmed, non-empty values.
func ParseCommaSeparatedStrings(val string) []string {
	if val == "" {
		return nil
	}
	var res []string
	for _, s := range strings.Split(val, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			res = append(res, s)
		}
	}
	return res
}

// ParseCommaSeparatedInts splits a comma-separated string into a slice of integers, skipping invalid entries.
func ParseCommaSeparatedInts[T Integer](val string, bitSize int) []T {
	if val == "" {
		return nil
	}
	var res []T
	for _, s := range strings.Split(val, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(s), 10, bitSize); err == nil {
			res = append(res, T(id))
		}
	}
	return res
}

