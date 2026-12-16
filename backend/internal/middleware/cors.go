package middleware

import (
	"net/http"
	"strings"

	"github.com/go-chi/cors"
)

func CorsMiddleware(allowedOrigin string, appEnv ...string) func(http.Handler) http.Handler {
	origins := []string{}
	if allowedOrigin != "" && allowedOrigin != "*" {
		origins = append(origins, strings.TrimRight(allowedOrigin, "/"))
	}

	isProd := len(appEnv) > 0 && strings.EqualFold(strings.TrimSpace(appEnv[0]), "production")
	if !isProd {
		origins = append(origins,
			"http://localhost:5173",
			"http://localhost:5174",
			"http://localhost:5175",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:5174",
			"http://localhost:3000",
		)
	}

	return cors.Handler(cors.Options{
		AllowedOrigins: origins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{
			"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Requested-With", "X-Call-Token",
			// GeoContextMiddleware's inputs — see internal/middleware/geo_context.go.
			"X-Country-ID", "X-Country-Code", "X-Zone-ID", "X-Lat", "X-Lng",
			// Merchant multi-store & Admin managed-store context headers.
			"X-Merchant-ID", "X-Manage-Merchant-ID",
		},
		ExposedHeaders: []string{
			"Link", "Content-Length",
			"X-Country-ID", "X-Country-Code", "X-Zone-ID", "X-Lat", "X-Lng",
		},
		AllowCredentials: true,
		MaxAge:           300,
	})
}
