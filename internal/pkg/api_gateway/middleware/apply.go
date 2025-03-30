package middleware

import "net/http"

type Func func(http.Handler) http.Handler

func Apply(handler http.Handler, middlewares ...Func) http.Handler {
	for _, m := range middlewares {
		handler = m(handler)
	}
	return handler
}
