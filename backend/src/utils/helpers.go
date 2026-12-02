package utils

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Version struct {
	CL    int
	Build int
}

var versionRe = regexp.MustCompile(`Release-(\d+)\.\d+-CL-(\d+)`)

var ErrNoVersion = errors.New("could not read version from user-agent")

func GetVersion(userAgent string) (Version, error) {
	m := versionRe.FindStringSubmatch(userAgent)
	if m == nil {
		return Version{}, ErrNoVersion
	}
	build, _ := strconv.Atoi(m[1])
	cl, _ := strconv.Atoi(m[2])
	return Version{CL: cl, Build: build}, nil
}

func ISO() string { return ISOOf(time.Now()) }

func ISOOf(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func UUID() string { return uuid.NewString() }

func ID() string { return strings.ReplaceAll(uuid.NewString(), "-", "") }

func Num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int32:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	}
	return 0
}

func Str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	}
	return true
}

func Map(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func Arr(v any) []any {
	if a, ok := v.([]any); ok {
		return a
	}
	return nil
}

func Path(v any, keys ...string) any {
	cur := v
	for _, k := range keys {
		m := Map(cur)
		if m == nil {
			return nil
		}
		cur = m[k]
	}
	return cur
}

func EnsureMap(m map[string]any, key string) map[string]any {
	if sub := Map(m[key]); sub != nil {
		return sub
	}
	sub := map[string]any{}
	m[key] = sub
	return sub
}

func Plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(count) + " " + noun + "s"
}
