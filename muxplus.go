// Package muxplus provides an enhanced router for standard net/http
// with support for route grouping and middleware chains.
//
// Key features:
//   - Route grouping with prefixes
//   - Middleware for groups and individual routes
//   - All standard HTTP methods (GET, POST, PUT, etc.)
//   - Route tracking and debugging
//   - Full compatibility with standard http.ServeMux
//
// Basic example:
//
//	package main
//
//	import (
//	    "net/http"
//	    "github.com/yourusername/muxplus"
//	)
//
//	func main() {
//	    mux := muxplus.New()
//
//	    // Global middleware
//	    mux.Use(loggingMiddleware)
//
//	    // Simple route
//	    mux.Get("/", homeHandler)
//
//	    // Route group with prefix
//	    api := mux.Group("/api")
//	    api.Use(authMiddleware)
//	    api.Get("/users", getUsersHandler)
//	    api.Post("/users", createUserHandler)
//
//	    // Start server
//	    http.ListenAndServe(":8080", mux.Mux)
//	}
package muxplus

import (
	"net/http"
)

// Middleware represents a middleware function that accepts an http.Handler
// and returns a new http.Handler, typically wrapping the original one.
type Middleware func(http.Handler) http.Handler

// MuxGroup represents a group of routes with a common prefix and middleware set.
// All routes within the group inherit the group's prefix and middleware.
type MuxGroup struct {
	prefix      string         // Route group prefix
	Mux         *http.ServeMux // Standard HTTP multiplexer
	middlewares []Middleware   // Middleware applied to all routes in the group
	routes      *[]Route       // List of all registered routes
}

// New creates and returns a new MuxGroup instance.
// The returned object can be used as the root route group.
func New() *MuxGroup {
	routes := make([]Route, 0)
	return &MuxGroup{
		Mux:    http.NewServeMux(),
		routes: &routes,
	}
}
