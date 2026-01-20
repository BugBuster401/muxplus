package muxplus

import "net/http"

// applyChain applies a middleware chain to a handler.
// Middleware are applied in reverse order (from last to first).
func applyChain(h http.Handler, mws []Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
