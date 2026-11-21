package webserver

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// LoggingMiddleware middleware para logging de peticiones
func (s *Server) loggingMiddleware() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &responseWriterWrapper{ResponseWriter: w}

			defer func() {
				duration := time.Since(start)
				status := ww.status
				if status == 0 {
					status = http.StatusOK
				}
				path := r.Pattern
				if path == "" {
					path = "<unmatched>"
				}
				s.logger.With(
					"method", r.Method,
					"path", path,
					"status", status,
					"duration", duration,
				).Info("Petición HTTP")
			}()

			next.ServeHTTP(ww, r)
		})
	}
}

// CORSMiddleware middleware para CORS
func (s *Server) corsMiddleware() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s.config.EnableCORS {
				w.Header().Add("Vary", "Origin")
			}
			origin := r.Header.Get("Origin")
			if !s.config.EnableCORS || origin == "" {
				next.ServeHTTP(w, r)
				return
			}
			// The legacy shared policy has no credential option. Wildcard
			// origins are therefore always noncredentialed.
			wildcard := contains(s.config.CORSOrigins, "*")
			allowed := wildcard || contains(s.config.CORSOrigins, origin)
			preflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
			if preflight {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
			}
			if !allowed {
				if preflight {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}
			if wildcard {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			if preflight {
				method := r.Header.Get("Access-Control-Request-Method")
				if !contains([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}, method) || !allowedCORSHeaders(r.Header.Get("Access-Control-Request-Headers")) {
					w.Header().Del("Access-Control-Allow-Origin")
					w.Header().Del("Access-Control-Allow-Credentials")
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RecoveryMiddleware middleware para recuperación de pánicos
func (s *Server) recoveryMiddleware() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					s.logger.With("panic_type", fmt.Sprintf("%T", err)).Error("Recovered from panic")
					w.WriteHeader(http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

// AuthMiddleware middleware de autenticación básica
func AuthMiddleware(validator func(token string) bool) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			if token == "" || !validator(token) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// responseWriterWrapper para capturar el status code
type responseWriterWrapper struct {
	http.ResponseWriter
	status int
}

func (w *responseWriterWrapper) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	if status >= 200 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseWriterWrapper) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

// Unwrap preserves access through http.ResponseController.
func (w *responseWriterWrapper) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *responseWriterWrapper) FlushError() error {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func allowedCORSHeaders(raw string) bool {
	for _, header := range strings.Split(raw, ",") {
		header = strings.TrimSpace(header)
		if header != "" && !strings.EqualFold(header, "Content-Type") && !strings.EqualFold(header, "Authorization") {
			return false
		}
	}
	return true
}

// contains verifica si un string está en un slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
