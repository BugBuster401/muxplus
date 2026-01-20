package muxplus

import (
	"net/http"
	"strings"
)

// handle registers a handler for the specified method and pattern.
// Internal method used by public route registration methods.
func (m *MuxGroup) handle(method string, pattern string, handler http.Handler, mws ...Middleware) {
	pattern = strings.TrimSpace(pattern)
	fullPath := strings.TrimSpace(method + " " + m.prefix + pattern)

	chain := append(m.middlewares, mws...)
	finalHandler := applyChain(handler, chain)

	*m.routes = append(*m.routes, Route{method: method, pattern: m.prefix + pattern, handler: handler})
	m.Mux.Handle(fullPath, finalHandler)
}

// Get registers a handler for GET requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Get(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("GET", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Post registers a handler for POST requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Post(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("POST", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Put registers a handler for PUT requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Put(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("PUT", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Patch registers a handler for PATCH requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Patch(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("PATCH", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Delete registers a handler for DELETE requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Delete(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("DELETE", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Connect registers a handler for CONNECT requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Connect(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("CONNECT", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Head registers a handler for HEAD requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Head(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("HEAD", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Options registers a handler for OPTIONS requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Options(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("OPTIONS", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Trace registers a handler for TRACE requests matching the pattern.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Trace(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("TRACE", pattern, http.HandlerFunc(handleFunc), mws...)
}

// Any registers a handler for ALL HTTP methods matching the pattern.
// The handler will be called for any HTTP method.
// Additional middleware are applied only to this specific route.
func (m *MuxGroup) Any(pattern string, handleFunc func(http.ResponseWriter, *http.Request), mws ...Middleware) {
	m.handle("", pattern, http.HandlerFunc(handleFunc), mws...)
}
