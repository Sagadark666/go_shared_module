package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Sagadark666/go_shared_module/pkg/circuitbreaker"
	"github.com/Sagadark666/go_shared_module/pkg/logging"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// Client es un cliente HTTP mejorado
type Client struct {
	httpClient     *http.Client
	config         *Config
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger //  Logger integrado
}

// New crea un nuevo cliente HTTP con configuración
func New(config *Config) *Client {
	if config == nil {
		config = DefaultConfig()
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: config.DialTimeout,
		}).DialContext,
		TLSHandshakeTimeout: config.TLSHandshakeTimeout,
		IdleConnTimeout:     config.IdleConnTimeout,
		MaxIdleConns:        config.MaxIdleConns,
		MaxIdleConnsPerHost: config.MaxIdleConnsPerHost,
		TLSClientConfig:     config.TLSConfig,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   config.Timeout,
	}

	// Initialize circuit breaker if enabled
	var cb *circuitbreaker.Breaker
	if config.CircuitBreakerEnabled {
		cbConfig := &circuitbreaker.Config{
			Name:            "httpclient",
			MaxFailures:     config.CircuitBreakerMaxFailures,
			Timeout:         config.CircuitBreakerTimeout,
			ResetTimeout:    config.CircuitBreakerTimeout * 3, // Reset timeout is 3x the timeout
			MaxTestRequests: 3,
		}
		cb = circuitbreaker.New(cbConfig)
	}

	client := &Client{
		httpClient:     httpClient,
		config:         config,
		circuitBreaker: cb,
		logger:         resolveLogger(config), //  Resolver logger
	}

	//  Log de inicialización
	client.logger.WithFields(map[string]interface{}{
		"timeout":              config.Timeout.String(),
		"retry_count":          config.RetryCount,
		"circuit_breaker":      config.CircuitBreakerEnabled,
		"request_logging":      config.EnableRequestLogging,
		"error_logging":        config.EnableErrorLogging,
		"retry_logging":        config.EnableRetryLogging,
		"cb_logging":           config.EnableCircuitBreakerLogging,
		"slow_request_logging": config.EnableSlowRequestLogging,
		"slow_threshold":       config.SlowRequestThreshold.String(),
	}).Info("HTTP client initialized")

	return client
}

// Resolver logger con fallback
func resolveLogger(config *Config) *logging.Logger {
	if config.Logger != nil {
		return config.Logger.WithFields(map[string]interface{}{
			"component": config.ComponentName,
			"service":   config.ServiceName,
		})
	}

	return logging.DefaultLogger.WithFields(map[string]interface{}{
		"component": config.ComponentName,
		"service":   config.ServiceName,
		"source":    "shared-module",
	})
}

// Request es la estructura para construir solicitudes
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Query   map[string]string
	Body    interface{} // Puede ser []byte, io.Reader, o cualquier struct para JSON
}

// Response representa la respuesta HTTP
type Response struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

// Do ejecuta una solicitud HTTP con manejo de reintentos y circuit breaker
func (c *Client) Do(ctx context.Context, req *Request) (*Response, error) {
	start := time.Now()

	//  Campos base para logging
	baseFields := map[string]interface{}{
		"method":   req.Method,
		"url":      req.URL,
		"has_body": req.Body != nil,
		"timeout":  c.config.Timeout.String(),
	}

	// Agregar query params si existen
	if len(req.Query) > 0 {
		baseFields["query_params"] = len(req.Query)
	}

	// If circuit breaker is not enabled, execute directly
	if c.circuitBreaker == nil {
		response, err := c.doRequestWithLogging(ctx, req, baseFields, start)
		c.logFinalResult(req, response, err, time.Since(start), baseFields, 0)
		return response, err
	}

	//  Execute with circuit breaker protection
	result, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		return c.doRequestWithLogging(ctx, req, baseFields, start)
	})

	if err != nil {
		//  Log específico para circuit breaker
		if circuitbreaker.IsCircuitOpenError(err) && c.config.EnableCircuitBreakerLogging {
			logFields := make(map[string]interface{})
			for k, v := range baseFields {
				logFields[k] = v
			}
			logFields["circuit_state"] = c.circuitBreaker.GetState().String()
			logFields["duration"] = time.Since(start).String()
			logFields["duration_ms"] = time.Since(start).Milliseconds()

			c.logger.WithFields(logFields).Warn("HTTP request blocked by circuit breaker")
		}

		c.logFinalResult(req, nil, err, time.Since(start), baseFields, 0)
		return nil, err
	}

	response := result.(*Response)
	c.logFinalResult(req, response, nil, time.Since(start), baseFields, 0)
	return response, nil
}

// doRequestWithLogging performs the actual HTTP request with retries and logging
func (c *Client) doRequestWithLogging(ctx context.Context, req *Request, baseFields map[string]interface{}, _ time.Time) (*Response, error) {
	var err error

	// Construir URL con query params
	u, err := url.Parse(req.URL)
	if err != nil {
		if c.config.EnableErrorLogging {
			logFields := make(map[string]interface{})
			for k, v := range baseFields {
				logFields[k] = v
			}
			logFields["error"] = err.Error()
			logFields["stage"] = "url_parsing"

			c.logger.WithFields(logFields).Error("Invalid URL in HTTP request")
		}
		return nil, err
	}

	q := u.Query()
	for key, value := range req.Query {
		q.Add(key, value)
	}
	u.RawQuery = q.Encode()

	// Preparar el cuerpo
	var body io.Reader
	var bodySize int64
	if req.Body != nil {
		switch b := req.Body.(type) {
		case []byte:
			body = bytes.NewReader(b)
			bodySize = int64(len(b))
		case io.Reader:
			body = b
			bodySize = -1 // Unknown size
		default:
			jsonData, err := json.Marshal(req.Body)
			if err != nil {
				if c.config.EnableErrorLogging {
					logFields := make(map[string]interface{})
					for k, v := range baseFields {
						logFields[k] = v
					}
					logFields["error"] = err.Error()
					logFields["stage"] = "json_marshaling"

					c.logger.WithFields(logFields).Error("Failed to marshal request body")
				}
				return nil, err
			}
			body = bytes.NewReader(jsonData)
			bodySize = int64(len(jsonData))
		}

		if bodySize > 0 {
			baseFields["body_size"] = bodySize
		}
	}

	// Crear solicitud HTTP
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, u.String(), body)
	if err != nil {
		if c.config.EnableErrorLogging {
			logFields := make(map[string]interface{})
			for k, v := range baseFields {
				logFields[k] = v
			}
			logFields["error"] = err.Error()
			logFields["stage"] = "request_creation"

			c.logger.WithFields(logFields).Error("Failed to create HTTP request")
		}
		return nil, err
	}

	// Añadir headers
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// Si se está enviando JSON y no se ha establecido el Content-Type
	if req.Body != nil && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	eligible := retryMethod(ctx, httpReq.Method)
	replayable := httpReq.Body == nil || httpReq.Body == http.NoBody || httpReq.GetBody != nil
	// Prevent the standard transport from treating an idempotency header alone
	// as permission to replay an unsafe request.
	if !eligible {
		httpReq.GetBody = nil
		_, idempotencyKey := httpReq.Header["Idempotency-Key"]
		_, legacyKey := httpReq.Header["X-Idempotency-Key"]
		if (idempotencyKey || legacyKey) && (httpReq.Body == nil || httpReq.Body == http.NoBody) {
			httpReq.Body = io.NopCloser(bytes.NewReader(nil))
		}
	}
	limit := max(0, c.config.RetryCount)
	var lastAttemptDuration time.Duration
	var previousError error
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			if attempt == 0 && httpReq.Body != nil {
				httpReq.Body.Close()
			}
			return nil, err
		}
		current := httpReq
		if attempt > 0 {
			wait := calculateBackoff(c.config, attempt)
			if c.config.EnableRetryLogging {
				fields := make(map[string]interface{}, len(baseFields)+2)
				for k, v := range baseFields {
					fields[k] = v
				}
				fields["attempt"] = uint64(attempt) + 1
				fields["max_attempts"] = uint64(limit) + 1
				fields["previous_attempt_duration"] = lastAttemptDuration.String()
				if previousError != nil {
					fields["previous_error"] = previousError.Error()
				}
				fields["backoff_duration"] = wait.String()
				c.logger.WithFields(fields).Warn("HTTP request retry")
			}
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			current, err = replayRequest(httpReq)
			if err != nil {
				return nil, err
			}
		}
		attemptStart := time.Now()
		resp, requestErr := c.httpClient.Do(current)
		lastAttemptDuration = time.Since(attemptStart)
		previousError = requestErr
		canRetry := eligible && replayable && attempt < limit && ctx.Err() == nil
		if requestErr != nil {
			if canRetry && shouldRetry(requestErr) {
				continue
			}
			if c.config.EnableErrorLogging {
				fields := make(map[string]interface{}, len(baseFields)+6)
				for k, v := range baseFields {
					fields[k] = v
				}
				fields["attempt"] = uint64(attempt) + 1
				fields["attempt_duration"] = lastAttemptDuration.String()
				fields["error"] = requestErr.Error()
				fields["error_type"] = fmt.Sprintf("%T", requestErr)
				fields["is_retryable"] = eligible && replayable && shouldRetry(requestErr)
				fields["final_attempt"] = true
				c.logger.WithFields(fields).Error("HTTP request attempt failed")
			}
			return nil, requestErr
		}
		if canRetry && shouldRetryStatus(resp.StatusCode) {
			resp.Body.Close()
			if c.config.EnableRetryLogging {
				fields := make(map[string]interface{}, len(baseFields)+4)
				for k, v := range baseFields {
					fields[k] = v
				}
				fields["attempt"] = uint64(attempt) + 1
				fields["status_code"] = resp.StatusCode
				fields["attempt_duration"] = lastAttemptDuration.String()
				fields["reason"] = "retryable_status_code"
				c.logger.WithFields(fields).Warn("HTTP request will retry due to status code")
			}
			continue
		}
		bodyBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			previousError = readErr
			if c.config.EnableErrorLogging {
				fields := make(map[string]interface{}, len(baseFields)+5)
				for k, v := range baseFields {
					fields[k] = v
				}
				fields["attempt"] = uint64(attempt) + 1
				fields["attempt_duration"] = lastAttemptDuration.String()
				fields["error"] = readErr.Error()
				fields["stage"] = "body_reading"
				fields["status_code"] = resp.StatusCode
				c.logger.WithFields(fields).Error("Failed to read response body")
			}
			if canRetry && shouldRetry(readErr) && (resp.StatusCode < 400 || shouldRetryStatus(resp.StatusCode)) {
				continue
			}
			return nil, readErr
		}
		return &Response{StatusCode: resp.StatusCode, Headers: resp.Header, Body: bodyBytes}, nil
	}
}

// Log del resultado final de la request
func (c *Client) logFinalResult(_ *Request, response *Response, err error, totalDuration time.Duration, baseFields map[string]interface{}, _ int) {
	logFields := make(map[string]interface{})
	for k, v := range baseFields {
		logFields[k] = v
	}

	logFields["total_duration"] = totalDuration.String()
	logFields["total_duration_ms"] = totalDuration.Milliseconds()

	if err != nil {
		// Error final
		logFields["error"] = err.Error()
		logFields["success"] = false

		if c.config.EnableErrorLogging {
			c.logger.WithFields(logFields).Error("HTTP request failed after all attempts")
		}
		return
	}

	// Éxito
	logFields["status_code"] = response.StatusCode
	logFields["response_size"] = len(response.Body)
	logFields["success"] = response.StatusCode >= 200 && response.StatusCode < 300

	// Detectar requests lentos
	if c.config.EnableSlowRequestLogging && totalDuration > c.config.SlowRequestThreshold {
		logFields["slow_request"] = true
		c.logger.WithFields(logFields).Warn("Slow HTTP request detected")
		return
	}

	// Log de éxito (solo si está habilitado)
	if c.config.EnableRequestLogging {
		c.logger.WithFields(logFields).Info("HTTP request completed successfully")
	}
}

// Get realiza una solicitud GET
func (c *Client) Get(ctx context.Context, url string, headers map[string]string) (*Response, error) {
	return c.Do(ctx, &Request{
		Method:  http.MethodGet,
		URL:     url,
		Headers: headers,
	})
}

// Post realiza una solicitud POST
func (c *Client) Post(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error) {
	return c.Do(ctx, &Request{
		Method:  http.MethodPost,
		URL:     url,
		Headers: headers,
		Body:    body,
	})
}

// Put realiza una solicitud PUT
func (c *Client) Put(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error) {
	return c.Do(ctx, &Request{
		Method:  http.MethodPut,
		URL:     url,
		Headers: headers,
		Body:    body,
	})
}

// Delete realiza una solicitud DELETE
func (c *Client) Delete(ctx context.Context, url string, headers map[string]string) (*Response, error) {
	return c.Do(ctx, &Request{
		Method:  http.MethodDelete,
		URL:     url,
		Headers: headers,
	})
}
