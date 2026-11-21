package httpclient

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"time"
)

// shouldRetry determina si se debe reintentar una solicitud
func shouldRetry(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// Verificar errores de red que pueden ser temporales
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() || netErr.Temporary() {
			return true
		}
	}

	return false
}

// WithNonIdempotentRetries explicitly permits POST/PATCH retries for operations
// whose safety the application has established. Replayability and retry limits
// still apply. An idempotency-key header alone does not grant permission.
func WithNonIdempotentRetries(ctx context.Context) context.Context {
	return context.WithValue(ctx, nonIdempotentRetriesKey{}, true)
}

type nonIdempotentRetriesKey struct{}

func retryMethod(ctx context.Context, method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	case http.MethodPost, http.MethodPatch:
		allowed, _ := ctx.Value(nonIdempotentRetriesKey{}).(bool)
		return allowed
	default:
		return false
	}
}

func replayRequest(original *http.Request) (*http.Request, error) {
	next := original.Clone(original.Context())
	if original.Body != nil && original.Body != http.NoBody {
		if original.GetBody == nil {
			return nil, fmt.Errorf("HTTP retry: request body is not replayable")
		}
		body, err := original.GetBody()
		if err != nil {
			if body != nil {
				body.Close()
			}
			return nil, fmt.Errorf("HTTP retry: replay request body: %w", err)
		}
		if body == nil {
			return nil, fmt.Errorf("HTTP retry: replay returned nil body")
		}
		next.Body = body
	}
	return next, nil
}

func shouldRetryStatus(statusCode int) bool {
	switch statusCode {
	case 408, 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

// Quadratic backoff with jitter, capped after jitter. Nonpositive waits mean
// no delay; RetryMaxWaitTime optionally imposes a tighter cap.
func calculateBackoff(config *Config, attempt int) time.Duration {
	if config.RetryWaitMin <= 0 || attempt <= 0 {
		return 0
	}
	capWait := config.RetryWaitMax
	if capWait <= 0 {
		capWait = config.RetryWaitMin
	}
	if config.RetryMaxWaitTime > 0 && config.RetryMaxWaitTime < capWait {
		capWait = config.RetryMaxWaitTime
	}
	wait := float64(config.RetryWaitMin)
	if config.RetryWaitMax > config.RetryWaitMin {
		wait *= float64(attempt) * float64(attempt)
		wait = math.Min(wait, float64(capWait)) * (0.5 + rand.Float64())
	}
	if wait >= float64(capWait) {
		return capWait
	}
	return time.Duration(wait)
}
