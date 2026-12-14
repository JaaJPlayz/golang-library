package handler

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"jaajplayz/backend/internal/service"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type API struct {
	service *service.Service
	logger  *slog.Logger
	pinger  Pinger
}

func New(svc *service.Service, logger *slog.Logger, pinger Pinger) http.Handler {
	api := &API{service: svc, logger: logger, pinger: pinger}

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(api.recoverPanic)
	router.Use(api.logRequests)

	router.NotFound(api.notFound)
	router.MethodNotAllowed(api.methodNotAllowed)

	router.Get("/healthz", api.health)

	router.Route("/api/v1", func(r chi.Router) {
		r.Route("/books", func(r chi.Router) {
			r.Get("/", api.listBooks)
			r.Post("/", api.createBook)
			r.Get("/{id}", api.getBook)
			r.Put("/{id}", api.updateBook)
			r.Delete("/{id}", api.deleteBook)
			r.Post("/{id}/borrow", api.borrowBook)
		})

		r.Route("/authors", func(r chi.Router) {
			r.Get("/", api.listAuthors)
			r.Post("/", api.createAuthor)
			r.Get("/{id}", api.getAuthor)
			r.Put("/{id}", api.updateAuthor)
			r.Delete("/{id}", api.deleteAuthor)
		})

		r.Route("/loans", func(r chi.Router) {
			r.Get("/", api.listLoans)
			r.Post("/{id}/return", api.returnLoan)
		})

		r.Route("/members", func(r chi.Router) {
			r.Get("/", api.listMembers)
			r.Post("/", api.createMember)
			r.Get("/{id}", api.getMember)
			r.Put("/{id}", api.updateMember)
			r.Delete("/{id}", api.deleteMember)
		})
	})

	return router
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if a.pinger != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := a.pinger.Ping(ctx); err != nil {
			a.logger.ErrorContext(ctx, "health check failed", slog.String("error", err.Error()))
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, errorEnvelope{
		Error: errorDetail{Code: "NOT_FOUND", Message: "Endpoint not found."},
	})
}

func (a *API) methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusMethodNotAllowed, errorEnvelope{
		Error: errorDetail{Code: "METHOD_NOT_ALLOWED", Message: "Method not allowed for this endpoint."},
	})
}

func (a *API) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				a.logger.ErrorContext(
					r.Context(),
					"panic recovered",
					slog.Any("panic", recovered),
					slog.String("stack", string(debug.Stack())),
				)
				writeJSON(w, http.StatusInternalServerError, errorEnvelope{
					Error: errorDetail{Code: "INTERNAL_ERROR", Message: "Internal server error."},
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.status != 0 {
		return
	}
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(body)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (a *API) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}

		a.logger.InfoContext(
			r.Context(),
			"http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			slog.Int64("duration_ms", time.Since(started).Milliseconds()),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)
	})
}
