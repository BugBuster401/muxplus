package muxplus

import (
	"fmt"
	"net/http"
	"reflect"
	"runtime"
	"strings"
)

type Middleware func(http.Handler) http.Handler

type Route struct {
	method  string
	pattern string
	handler http.Handler
}

type MuxGroup struct {
	prefix      string
	Mux         *http.ServeMux
	middlewares []Middleware
	routes      *[]Route
}

func New() *MuxGroup {
	routes := make([]Route, 0)
	return &MuxGroup{
		Mux:    http.NewServeMux(),
		routes: &routes,
	}
}

func (m *MuxGroup) Group(prefix string) *MuxGroup {
	return &MuxGroup{
		prefix:      m.prefix + strings.TrimSuffix(prefix, "/"),
		Mux:         m.Mux,
		middlewares: append([]Middleware{}, m.middlewares...),
		routes:      m.routes,
	}
}

func (m *MuxGroup) Use(mws ...Middleware) {
	m.middlewares = append(m.middlewares, mws...)
}

func applyChain(h http.Handler, mws []Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func (m *MuxGroup) handle(method string, pattern string, handler http.Handler, mws ...Middleware) {
	pattern = strings.TrimSpace(pattern)
	fullPath := strings.TrimSpace(method + " " + m.prefix + pattern)

	chain := append(m.middlewares, mws...)
	finalHandler := applyChain(handler, chain)

	*m.routes = append(*m.routes, Route{method: method, pattern: m.prefix + pattern, handler: handler})
	m.Mux.Handle(fullPath, finalHandler)
}

func (m *MuxGroup) Get(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("GET", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Post(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("POST", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Put(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("PUT", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Patch(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("PATCH", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Delete(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("DELETE", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Connect(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("CONNECT", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Head(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("HEAD", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Options(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("OPTIONS", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Trace(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("TRACE", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) Any(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("", pattern, http.HandlerFunc(handleFunc), mws...)
}

func (m *MuxGroup) PrintRoutes() {
	fmt.Println("Registered routes:")
	for _, r := range *m.routes {
		fmt.Printf("%-6s %-50s -> %s\n", r.method, r.pattern, nameOfHandler(r.handler))
	}
}

func nameOfHandler(h http.Handler) string {
	switch v := h.(type) {
	case http.HandlerFunc:
		return runtime.FuncForPC(reflect.ValueOf(v).Pointer()).Name()
	default:
		return fmt.Sprintf("%T", h)
	}
}
