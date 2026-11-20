package middleware

import (
	"net/http"

	"github.com/go-chi/cors"
)

func CorsMiddleware(allowedOrigin string) func(http.Handler) http.Handler {
	origins := []string{}
	if allowedOrigin != "" && allowedOrigin != "*" {
		origins = append(origins, allowedOrigin)
	}

	return cors.Handler(cors.Options{
		AllowedOrigins: append(origins,
			"http://localhost:5173",
			"http://localhost:5174",
			"http://localhost:5175",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:5174",
			"http://localhost:3000",
		),
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Requested-With"},
		ExposedHeaders:   []string{"Link", "Content-Length"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}
