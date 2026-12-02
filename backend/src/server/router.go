package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"evora/src/utils"
)

const maxBodySize = 32 << 20

type KV struct {
	K string
	V any
}

type O []KV

func (o O) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, kv := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(kv.K)
		buf.Write(k)
		buf.WriteByte(':')
		v, err := Marshal(kv.V)
		if err != nil {
			return nil, err
		}
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

type Ctx struct {
	W      http.ResponseWriter
	R      *http.Request
	status int
	body   []byte
	read   bool
}

func (c *Ctx) Param(name string) string { return c.R.PathValue(name) }

func (c *Ctx) Query(name string) string { return c.R.URL.Query().Get(name) }

func (c *Ctx) HasQuery(name string) bool { return c.R.URL.Query().Has(name) }

func (c *Ctx) Queries(name string) []string { return c.R.URL.Query()[name] }

func (c *Ctx) Header(name string) string { return c.R.Header.Get(name) }

func (c *Ctx) SetHeader(name, value string) { c.W.Header().Set(name, value) }

func (c *Ctx) Status(code int) { c.status = code }

func (c *Ctx) Body() []byte {
	if !c.read {
		c.body, _ = io.ReadAll(io.LimitReader(c.R.Body, maxBodySize))
		c.read = true
	}
	return c.body
}

func (c *Ctx) BindJSON() map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal(c.Body(), &out)
	return out
}

func (c *Ctx) Form() map[string]string {
	out := map[string]string{}
	c.R.Body = io.NopCloser(bytes.NewReader(c.Body()))
	if err := c.R.ParseForm(); err == nil {
		for k, v := range c.R.PostForm {
			if len(v) > 0 {
				out[k] = v[0]
			}
		}
	}
	return out
}

func (c *Ctx) code(def ...int) int {
	if len(def) > 0 {
		return def[0]
	}
	if c.status != 0 {
		return c.status
	}
	return http.StatusOK
}

func (c *Ctx) JSON(v any, status ...int) {
	b, err := Marshal(v)
	if err != nil {
		c.Error(err)
		return
	}
	c.Raw(b, "application/json", status...)
}

func (c *Ctx) Text(s string, status ...int) {
	c.Raw([]byte(s), "text/plain; charset=UTF-8", status...)
}

func (c *Ctx) Raw(b []byte, contentType string, status ...int) {
	code := c.code(status...)
	if c.W.Header().Get("Content-Type") == "" && contentType != "" {
		c.W.Header().Set("Content-Type", contentType)
	}
	c.W.WriteHeader(code)
	if code != http.StatusNoContent && code != http.StatusNotModified {
		_, _ = c.W.Write(b)
	}
}

func (c *Ctx) NoContent() { c.W.WriteHeader(http.StatusNoContent) }

func (c *Ctx) Error(err error) {
	utils.LogError(err)
	c.W.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	c.W.WriteHeader(http.StatusInternalServerError)
	_, _ = c.W.Write([]byte("Internal Server Error"))
}

type Handler func(c *Ctx)

type segmentKind int

const (
	wildcardSegment segmentKind = iota
	paramSegment
	literalSegment
)

type segment struct {
	kind  segmentKind
	value string
}

type route struct {
	method   string
	segments []segment
	handler  Handler
}

type App struct {
	routes []route
	Log    bool
}

func New() *App { return &App{} }

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func parsePattern(path string) []segment {
	parts := splitPath(path)
	segments := make([]segment, 0, len(parts))
	for _, part := range parts {
		switch {
		case part == "*":
			segments = append(segments, segment{kind: wildcardSegment})
		case strings.HasPrefix(part, ":"):
			segments = append(segments, segment{kind: paramSegment, value: part[1:]})
		default:
			segments = append(segments, segment{kind: literalSegment, value: part})
		}
	}
	return segments
}

func samePattern(a, b []segment) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].kind != b[i].kind || (a[i].kind == literalSegment && a[i].value != b[i].value) {
			return false
		}
	}
	return true
}

func (a *App) Handle(method, path string, h Handler) {
	segments := parsePattern(path)
	for _, existing := range a.routes {
		if existing.method == method && samePattern(existing.segments, segments) {
			return
		}
	}
	a.routes = append(a.routes, route{method: method, segments: segments, handler: h})
}

func (a *App) GET(p string, h Handler)    { a.Handle(http.MethodGet, p, h) }
func (a *App) POST(p string, h Handler)   { a.Handle(http.MethodPost, p, h) }
func (a *App) PUT(p string, h Handler)    { a.Handle(http.MethodPut, p, h) }
func (a *App) PATCH(p string, h Handler)  { a.Handle(http.MethodPatch, p, h) }
func (a *App) DELETE(p string, h Handler) { a.Handle(http.MethodDelete, p, h) }

func (rt *route) match(parts []string) (map[string]string, []segmentKind, bool) {
	params := map[string]string{}
	score := make([]segmentKind, 0, len(rt.segments))
	for i, seg := range rt.segments {
		last := i == len(rt.segments)-1
		if seg.kind == wildcardSegment && last {
			params["wildcard"] = strings.Join(parts[min(i, len(parts)):], "/")
			score = append(score, wildcardSegment)
			return params, score, true
		}
		if i >= len(parts) {
			return nil, nil, false
		}
		switch seg.kind {
		case literalSegment:
			if parts[i] != seg.value {
				return nil, nil, false
			}
		case paramSegment:
			params[seg.value] = parts[i]
		}
		score = append(score, seg.kind)
	}
	if len(parts) != len(rt.segments) {
		return nil, nil, false
	}
	return params, score, true
}

func moreSpecific(a, b []segmentKind) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return len(a) > len(b)
}

func (a *App) find(method, path string) (*route, map[string]string) {
	parts := splitPath(path)
	var best *route
	var bestParams map[string]string
	var bestScore []segmentKind
	for i := range a.routes {
		rt := &a.routes[i]
		if rt.method != method && !(method == http.MethodHead && rt.method == http.MethodGet) {
			continue
		}
		params, score, ok := rt.match(parts)
		if ok && (best == nil || moreSpecific(score, bestScore)) {
			best, bestParams, bestScore = rt, params, score
		}
	}
	return best, bestParams
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if len(r.URL.Path) > 1 && strings.HasSuffix(r.URL.Path, "/") {
		r.URL.Path = strings.TrimRight(r.URL.Path, "/")
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,POST,DELETE,PATCH")
		if h := r.Header.Get("Access-Control-Request-Headers"); h != "" {
			w.Header().Set("Access-Control-Allow-Headers", h)
			w.Header().Add("Vary", "Access-Control-Request-Headers")
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	rec := &recorder{ResponseWriter: w, status: 200}
	if a.Log {
		utils.Plain(fmt.Sprintf("<-- %s %s", r.Method, r.URL.Path))
		defer func() {
			utils.Plain(fmt.Sprintf("--> %s %s %s %s", r.Method, r.URL.Path, utils.ColorStatus(rec.status), time.Since(start).Round(time.Millisecond)))
		}()
	}

	c := &Ctx{W: rec, R: r}
	rt, params := a.find(r.Method, r.URL.Path)
	if rt == nil {
		c.JSON(O{{"error", "Route not found!"}}, http.StatusNotFound)
		return
	}
	for name, value := range params {
		r.SetPathValue(name, value)
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			c.Error(fmt.Errorf("panic on %s %s: %v", r.Method, r.URL.Path, recovered))
		}
	}()
	rt.handler(c)
}
