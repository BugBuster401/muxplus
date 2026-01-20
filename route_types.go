package muxplus

import (
	"fmt"
	"net/http"
	"reflect"
	"runtime"
)

// Route describes a registered route with method, pattern and handler information.
type Route struct {
	method  string
	pattern string
	handler http.Handler
}

// PrintRoutes prints all registered routes to the console
// with information about method, pattern and handler name.
// Useful for debugging and understanding application structure.
func (m *MuxGroup) PrintRoutes() {
	fmt.Println("Registered routes:")
	for _, r := range *m.routes {
		fmt.Printf("%-6s %-50s -> %s\n", r.method, r.pattern, nameOfHandler(r.handler))
	}
}

// nameOfHandler returns the function name of a handler.
// Used for displaying information about registered handlers.
func nameOfHandler(h http.Handler) string {
	switch v := h.(type) {
	case http.HandlerFunc:
		return runtime.FuncForPC(reflect.ValueOf(v).Pointer()).Name()
	default:
		return fmt.Sprintf("%T", h)
	}
}
