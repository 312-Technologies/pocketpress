package middleware

import "net/http"

// RouteRegistrar is the subset of ServeMux needed to register API routes.
type RouteRegistrar interface {
	Handle(string, http.Handler)
	HandleFunc(string, func(http.ResponseWriter, *http.Request))
}
