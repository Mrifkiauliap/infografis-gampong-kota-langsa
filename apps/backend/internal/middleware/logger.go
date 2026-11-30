package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/langsa-gampong/infografis-backend/internal/response"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	if sr.status == 0 {
		sr.status = http.StatusOK
	}
	n, err := sr.ResponseWriter.Write(b)
	sr.bytes += n
	return n, err
}

// RequestLogger logs every HTTP request via slog, elevating 4xx anomalies to WARN and 5xx failures to ERROR.
func RequestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			audit := &response.RequestAudit{}
			r = r.WithContext(response.WithAudit(r.Context(), audit))

			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)

			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			latencyMs := float64(time.Since(start).Microseconds()) / 1000.0

			attrs := []slog.Attr{
				slog.String("request_id", chimw.GetReqID(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", status),
				slog.Float64("latency_ms", latencyMs),
				slog.Int("bytes", rec.bytes),
				slog.String("remote_ip", r.RemoteAddr),
			}
			if audit.UserID > 0 {
				attrs = append(attrs, slog.Int64("user_id", audit.UserID), slog.String("role", audit.UserRole))
			}
			if audit.Message != "" {
				attrs = append(attrs, slog.String("reason", audit.Message))
			}
			if audit.Err != nil {
				attrs = append(attrs, slog.Any("error", audit.Err))
			}

			switch {
			case status >= 500:
				slog.LogAttrs(r.Context(), slog.LevelError, "http request failed", attrs...)
			case status >= 400:
				slog.LogAttrs(r.Context(), slog.LevelWarn, "http request rejected", attrs...)
			case r.URL.Path == "/api/v1/health":
				slog.LogAttrs(r.Context(), slog.LevelDebug, "http health check", attrs...)
			default:
				slog.LogAttrs(r.Context(), slog.LevelInfo, "http request", attrs...)
			}
		})
	}
}

// Recoverer catches panics/exceptions during HTTP handling, logs a structured ERROR with stack trace,
// and writes a safe 500 JSON response.
func Recoverer(appDebug bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recVal := recover(); recVal != nil {
					if recVal == http.ErrAbortHandler {
						panic(recVal)
					}

					stack := string(debug.Stack())
					slog.Error("panic recovered in http handler",
						slog.String("request_id", chimw.GetReqID(r.Context())),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.String("panic", fmt.Sprintf("%v", recVal)),
						slog.String("stack", stack),
					)

					if a, ok := response.AuditFromContext(r.Context()); ok {
						a.Message = "panic recovered"
						a.Err = fmt.Errorf("panic: %v", recVal)
					}

					if appDebug {
						response.Error(w, http.StatusInternalServerError, fmt.Sprintf("Internal server panic: %v", recVal))
						return
					}
					response.Error(w, http.StatusInternalServerError, "Terjadi kesalahan internal server")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
