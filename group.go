package muxplus

import "strings"

// Group creates a new route group with the specified prefix.
// The new group inherits middleware from the parent group.
// The prefix is appended to the parent group's prefix.
//
// Example:
//
//	api := mux.Group("/api")      // prefix: "/api"
//	v1 := api.Group("/v1")        // prefix: "/api/v1"
func (m *MuxGroup) Group(prefix string) *MuxGroup {
	return &MuxGroup{
		prefix:      m.prefix + strings.TrimSuffix(prefix, "/"),
		Mux:         m.Mux,
		middlewares: append([]Middleware{}, m.middlewares...),
		routes:      m.routes,
	}
}

// Use adds one or more middleware to the route group.
// Middleware are applied to all routes in the group in the order they were added.
//
// Example:
//
//	mux.Use(loggingMiddleware, authMiddleware)
func (m *MuxGroup) Use(mws ...Middleware) {
	m.middlewares = append(m.middlewares, mws...)
}
