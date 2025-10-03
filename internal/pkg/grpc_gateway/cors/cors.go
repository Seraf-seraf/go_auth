package cors

import (
	"github.com/rs/cors"
	"net/http"
)

func NewCorsHandler() *cors.Cors {
	return cors.New(cors.Options{
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders:   []string{"*"},
		MaxAge:           600,
		AllowCredentials: true,
	})
}
