package httpclient

import (
	"context"
	"errors"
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

// shouldRetryStatus determina si un código de estado es retryable
func shouldRetryStatus(statusCode int) bool {
	// Reintentar en errores 5xx y algunos 4xx específicos
	return statusCode == http.StatusRequestTimeout ||
		statusCode == http.StatusTooManyRequests ||
		statusCode >= http.StatusInternalServerError
}

// calculateBackoff calcula el tiempo de espera entre reintentos
func calculateBackoff(config *Config, attempt int) time.Duration {
	// Backoff exponencial con jitter
	min := float64(config.RetryWaitMin)
	max := float64(config.RetryWaitMax)

	if max <= min {
		return config.RetryWaitMin
	}

	wait := min * float64(attempt*attempt)
	if wait > max {
		wait = max
	}

	// Aplicar jitter
	wait = wait * (0.5 + rand.Float64())

	if config.RetryMaxWaitTime > 0 && time.Duration(wait) > config.RetryMaxWaitTime {
		return config.RetryMaxWaitTime
	}

	return time.Duration(wait)
}
