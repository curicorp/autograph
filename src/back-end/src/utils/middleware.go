package utils

import (
	"backend/slogger"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Helper function to determine the allowed origin
func getAllowedOrigin(origin string) string {
	slog.Debug("Requested origin", slog.String("origin", origin))
	env := GetBackendEnvironment()
	var allowedOrigins []string
	// TODO: This is probably redunandnt and we should look at passing around relative urls in all of our API calls?
	if env == ENV_BACKEND_DEVELOPMENT {
		// anything goes in development
		return origin
	} else {
		allowedOrigins = []string{"https://test.ezbuild.dev"}
	}
	for _, allowed := range allowedOrigins {
		if strings.HasPrefix(origin, allowed) {
			return origin
		}
	}
	return ""
}

func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", getAllowedOrigin(r.Header.Get("Origin")))
			w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")

			// Check if it's a preflight request
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
		}

		// Call the next handler
		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// implements the http.Flusher interface required for SSE
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceId := uuid.New().String()

		w.Header().Set("trace-id", traceId)

		clientIp := ""
		realClientIp := w.Header().Get("CF-Connecting-IP")
		xForwardedFor := w.Header().Get("X-Forwarded-For")

		if realClientIp != "" {
			clientIp = r.RemoteAddr
		} else if xForwardedFor != "" {
			clientIp = xForwardedFor
		} else {
			clientIp = r.RemoteAddr
		}

		ctx := r.Context()

		ctx = slogger.AppendContextFields(ctx,
			slog.String("trace_id", traceId),
			slog.String("client_ip", clientIp),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
		)

		req := r.WithContext(ctx)

		start := time.Now()

		wrapped := &responseWriter{
			ResponseWriter: w,
			StatusCode:     200,
		}

		next.ServeHTTP(wrapped, req)

		// everything below runs AFTER the handler chain completes
		slog.InfoContext(req.Context(), "request completed",
			slog.Int64("elapsed_time_ns", time.Since(start).Nanoseconds()),
			slog.Int("status_code", wrapped.StatusCode),
		)
	})
}

func Chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
