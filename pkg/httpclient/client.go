package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"time"
)

// Client es un cliente HTTP mejorado
type Client struct {
	httpClient     *http.Client
	config         *Config
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger // ✅ Logger integrado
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
		logger:         resolveLogger(config), // ✅ Resolver logger
	}

	// ✅ Log de inicialización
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

// ✅ Resolver logger con fallback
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

	// ✅ Campos base para logging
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

	// ✅ Execute with circuit breaker protection
	result, err := c.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		return c.doRequestWithLogging(ctx, req, baseFields, start)
	})

	if err != nil {
		// ✅ Log específico para circuit breaker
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
	var resp *http.Response
	var err error
	var bodyBytes []byte
	var lastAttemptDuration time.Duration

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

	// Realizar la solicitud con reintentos
	for attempt := 0; attempt <= c.config.RetryCount; attempt++ {
		attemptStart := time.Now()

		if attempt > 0 {
			backoffDuration := calculateBackoff(c.config, attempt)

			// ✅ Log de reintento
			if c.config.EnableRetryLogging {
				retryFields := make(map[string]interface{})
				for k, v := range baseFields {
					retryFields[k] = v
				}
				retryFields["attempt"] = attempt + 1
				retryFields["max_attempts"] = c.config.RetryCount + 1
				retryFields["backoff_duration"] = backoffDuration.String()

				// ✅ Solo agregar previous_error si err no es nil
				if err != nil {
					retryFields["previous_error"] = err.Error()
				}
				retryFields["previous_attempt_duration"] = lastAttemptDuration.String()

				c.logger.WithFields(retryFields).Warn("HTTP request retry")
			}

			select {
			case <-time.After(backoffDuration):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		resp, err = c.httpClient.Do(httpReq)
		lastAttemptDuration = time.Since(attemptStart)

		if err != nil {
			// ✅ Log de error en attempt (solo si no va a reintentar)
			if !shouldRetry(err) || attempt == c.config.RetryCount {
				if c.config.EnableErrorLogging {
					errorFields := make(map[string]interface{})
					for k, v := range baseFields {
						errorFields[k] = v
					}
					errorFields["attempt"] = attempt + 1
					errorFields["attempt_duration"] = lastAttemptDuration.String()
					errorFields["error"] = err.Error()
					errorFields["error_type"] = fmt.Sprintf("%T", err)
					errorFields["is_retryable"] = shouldRetry(err)

					if attempt == c.config.RetryCount {
						errorFields["final_attempt"] = true
					}

					c.logger.WithFields(errorFields).Error("HTTP request attempt failed")
				}
			}

			if !shouldRetry(err) {
				return nil, err
			}
			continue
		}

		// ✅ CRÍTICO: Leer y cerrar el body inmediatamente (NO usar defer en loop)
		bodyBytes, err = io.ReadAll(resp.Body)
		resp.Body.Close() // ✅ Cerrar inmediatamente después de leer

		if err != nil {
			if c.config.EnableErrorLogging {
				errorFields := make(map[string]interface{})
				for k, v := range baseFields {
					errorFields[k] = v
				}
				errorFields["attempt"] = attempt + 1
				errorFields["attempt_duration"] = lastAttemptDuration.String()
				errorFields["error"] = err.Error()
				errorFields["stage"] = "body_reading"
				errorFields["status_code"] = resp.StatusCode

				c.logger.WithFields(errorFields).Error("Failed to read response body")
			}

			if !shouldRetry(err) {
				return nil, err
			}
			continue
		}

		// Verificar si el código de estado es retryable
		if shouldRetryStatus(resp.StatusCode) && attempt < c.config.RetryCount {
			// ✅ Log de status code retryable
			if c.config.EnableRetryLogging {
				retryFields := make(map[string]interface{})
				for k, v := range baseFields {
					retryFields[k] = v
				}
				retryFields["attempt"] = attempt + 1
				retryFields["status_code"] = resp.StatusCode
				retryFields["response_size"] = len(bodyBytes)
				retryFields["attempt_duration"] = lastAttemptDuration.String()
				retryFields["reason"] = "retryable_status_code"

				c.logger.WithFields(retryFields).Warn("HTTP request will retry due to status code")
			}
			// ✅ El body ya se cerró arriba, seguro hacer continue
			continue
		}

		break
	}

	if err != nil {
		return nil, err
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       bodyBytes,
	}, nil
}

// ✅ Log del resultado final de la request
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
