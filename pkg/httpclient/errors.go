package httpclient

import (
	"errors"
	"fmt"
	"net"
	"net/http"
)

// Errores comunes
var (
	ErrRequestTimeout      = errors.New("request timeout")
	ErrTooManyRedirects    = errors.New("too many redirects")
	ErrCircuitOpen         = errors.New("circuit breaker is open")
	ErrMaxRetriesExceeded  = errors.New("max retries exceeded")
	ErrInvalidHTTPResponse = errors.New("invalid HTTP response")
)

// HTTPError representa un error HTTP con código de estado
type HTTPError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP error: %s", e.Status)
}

// NewHTTPError crea un nuevo error HTTP
func NewHTTPError(resp *http.Response, body []byte) error {
	return &HTTPError{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       body,
	}
}

// IsTimeoutError verifica si el error es por timeout
func IsTimeoutError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return false
}
