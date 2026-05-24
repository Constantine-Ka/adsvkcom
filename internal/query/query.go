package query

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DateTimeLayout = "2006-01-02 15:04:05"

func JoinIDs[T ~int | ~int32 | ~int64 | ~uint32 | ~uint64](ids []T) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(int64(id), 10)
	}
	return strings.Join(parts, ",")
}

func JoinStrings(ss []string) string {
	return strings.Join(ss, ",")
}

func SetInt(q url.Values, key string, value int64) {
	if value != 0 {
		q.Set(key, strconv.FormatInt(value, 10))
	}
}

func SetIntSlice(q url.Values, key string, values []uint32) {
	if len(values) > 0 {
		q.Set(key, JoinIDs(values))
	}
}

func SetInt64Slice(q url.Values, key string, values []int64) {
	if len(values) > 0 {
		q.Set(key, JoinIDs(values))
	}
}

func SetStringSlice(q url.Values, key string, values []string) {
	if len(values) > 0 {
		q.Set(key, JoinStrings(values))
	}
}

func SetTime(q url.Values, key string, t *time.Time) {
	if t != nil {
		q.Set(key, t.Format(DateTimeLayout))
	}
}

func SetBoolFlag(q url.Values, key string, value bool) {
	if value {
		q.Set(key, "1")
	}
}

func SetString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}
