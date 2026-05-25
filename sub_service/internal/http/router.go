package http

import (
	"net/http"
	"time"

	"sub_service/internal/repository"
	"sub_service/logging"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(repo *repository.Repository) http.Handler {
	// Create a new Chi router.
	// This is the main object that will hold all your routes (endpoints).
	r := chi.NewRouter()

	// Add middleware that logs every incoming request.
	// This is Chi's built‑in logger (method, path, status, etc.).
	r.Use(middleware.Logger)

	// Add middleware that recovers from panics.
	// If your code crashes, this prevents the whole server from dying
	// and instead returns a 500 error.
	r.Use(middleware.Recoverer)

	// Request wrapper, records start time, calls next hanles, log duration
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now() //time started

			next.ServeHTTP(w, r) //next handler

			//Log
			logging.Logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"duration", time.Since(start).String(),
			)
		})
	})

	//handle
	h := &SubscriptionHandler{Repo: repo}

	// "health check" not neccesary for running localy
	// r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("OK"))
	// })

	// Swagger UI endpoint
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Sub routes
	r.Get("/subscriptions", h.List)
	r.Post("/subscriptions", h.Create)
	r.Get("/subscriptions/{id}", h.GetByID)
	r.Put("/subscriptions/{id}", h.Update)
	r.Delete("/subscriptions/{id}", h.Delete)
	r.Get("/subscriptions/total", h.TotalCost)

	return r
}
