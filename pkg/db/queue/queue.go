package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"shared-module/pkg/circuitbreaker"
	"shared-module/pkg/logging"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Queue representa una cola FIFO usando Redis
type Queue struct {
	Name           string
	client         *redis.Client
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger // ✅ Logger integrado
	config         *QueueConfig    // ✅ Configuración
}

// QueueConfig configura el comportamiento de la cola
type QueueConfig struct {
	// Redis connection
	RedisClient *redis.Client

	// ✅ Logging configuration (opcional)
	Logger                      *logging.Logger
	ServiceName                 string
	ComponentName               string
	EnableDetailedLogging       bool // Log de operaciones exitosas
	EnableErrorLogging          bool // Log de errores (recomendado: true)
	EnableCircuitBreakerLogging bool // Log de circuit breaker events

	// Circuit breaker configuration (opcional)
	CircuitBreakerEnabled      bool          `default:"true"`
	CircuitBreakerMaxFailures  int           `default:"3"`
	CircuitBreakerTimeout      time.Duration `default:"5s"`
	CircuitBreakerResetTimeout time.Duration `default:"15s"`
}

// New crea una nueva instancia de cola (mantiene compatibilidad con worker.go)
func New(name string, client *redis.Client) *Queue {
	return NewQueue(name, &QueueConfig{
		RedisClient:                 client,
		ServiceName:                 getEnv("SERVICE_NAME", "unknown"),
		ComponentName:               "queue",
		EnableDetailedLogging:       getEnv("QUEUE_ENABLE_DETAILED_LOGGING", "false") == "true",
		EnableErrorLogging:          getEnv("QUEUE_ENABLE_ERROR_LOGGING", "true") == "true",
		EnableCircuitBreakerLogging: getEnv("QUEUE_ENABLE_CB_LOGGING", "true") == "true",
		CircuitBreakerEnabled:       true,
		CircuitBreakerMaxFailures:   3,
		CircuitBreakerTimeout:       5 * time.Second,
		CircuitBreakerResetTimeout:  15 * time.Second,
	})
}

// NewQueue crea una nueva instancia de cola con circuit breaker transparente
func NewQueue(name string, config *QueueConfig) *Queue {
	if config == nil {
		config = &QueueConfig{
			ServiceName:                 getEnv("SERVICE_NAME", "unknown"),
			ComponentName:               "queue",
			EnableDetailedLogging:       getEnv("QUEUE_ENABLE_DETAILED_LOGGING", "false") == "true",
			EnableErrorLogging:          getEnv("QUEUE_ENABLE_ERROR_LOGGING", "true") == "true",
			EnableCircuitBreakerLogging: getEnv("QUEUE_ENABLE_CB_LOGGING", "true") == "true",
			CircuitBreakerEnabled:       true,
			CircuitBreakerMaxFailures:   3,
			CircuitBreakerTimeout:       5 * time.Second,
			CircuitBreakerResetTimeout:  15 * time.Second,
		}
	}

	queueName := name
	if name != "" && name[0:6] != "queue:" {
		queueName = fmt.Sprintf("queue:%s", name)
	}

	queue := &Queue{
		Name:   queueName,
		client: config.RedisClient,
		config: config,
		logger: resolveLogger(config), // ✅ Resolver logger
	}

	// ✅ Log de inicialización (siempre útil)
	queue.logger.Info("Queue initialized", map[string]interface{}{
		"queue_name":       queueName,
		"circuit_breaker":  config.CircuitBreakerEnabled,
		"detailed_logging": config.EnableDetailedLogging,
		"error_logging":    config.EnableErrorLogging,
		"cb_logging":       config.EnableCircuitBreakerLogging,
	})

	// ✅ Inicializar circuit breaker transparentemente si está habilitado
	if config.CircuitBreakerEnabled {
		cbConfig := &circuitbreaker.Config{
			Name:            fmt.Sprintf("queue_%s", name),
			MaxFailures:     config.CircuitBreakerMaxFailures,
			Timeout:         config.CircuitBreakerTimeout,
			ResetTimeout:    config.CircuitBreakerResetTimeout,
			MaxTestRequests: 3,
		}
		queue.circuitBreaker = circuitbreaker.New(cbConfig)

		if config.EnableCircuitBreakerLogging {
			queue.logger.Info("Circuit breaker configured", map[string]interface{}{
				"queue_name":    queueName,
				"cb_name":       cbConfig.Name,
				"max_failures":  cbConfig.MaxFailures,
				"timeout":       cbConfig.Timeout.String(),
				"reset_timeout": cbConfig.ResetTimeout.String(),
			})
		}
	}

	return queue
}

// ✅ Resolver logger con fallback
func resolveLogger(config *QueueConfig) *logging.Logger {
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

// Enqueue agrega un elemento al final de la cola
func (q *Queue) Enqueue(ctx context.Context, item interface{}) error {
	jsonData, err := json.Marshal(item)
	if err != nil {
		// ✅ Log de error de serialización
		if q.config.EnableErrorLogging {
			q.logger.Error("Failed to marshal queue item", map[string]interface{}{
				"queue_name": q.Name,
				"error":      err.Error(),
				"item_type":  fmt.Sprintf("%T", item),
			})
		}
		return fmt.Errorf("error marshaling queue item: %w", err)
	}

	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		_, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, q.client.LPush(ctx, q.Name, jsonData).Err()
		})

		if err != nil {
			// ✅ Log específico según el tipo de error
			if circuitbreaker.IsCircuitOpenError(err) {
				if q.config.EnableCircuitBreakerLogging {
					q.logger.Warn("Enqueue blocked by circuit breaker", map[string]interface{}{
						"queue_name": q.Name,
						"cb_state":   q.circuitBreaker.GetState().String(),
						"item_type":  fmt.Sprintf("%T", item),
					})
				}
			} else if q.config.EnableErrorLogging {
				q.logger.Error("Enqueue operation failed", map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"item_type":  fmt.Sprintf("%T", item),
				})
			}
			return err
		}

		// ✅ Log de éxito (solo si está habilitado)
		if q.config.EnableDetailedLogging {
			q.logger.Debug("Item enqueued successfully", map[string]interface{}{
				"queue_name": q.Name,
				"item_type":  fmt.Sprintf("%T", item),
			})
		}
		return nil
	}

	// Fallback sin circuit breaker para compatibilidad
	err = q.client.LPush(ctx, q.Name, jsonData).Err()
	if err != nil && q.config.EnableErrorLogging {
		q.logger.Error("Enqueue operation failed", map[string]interface{}{
			"queue_name": q.Name,
			"error":      err.Error(),
			"item_type":  fmt.Sprintf("%T", item),
		})
	}
	return err
}

// Dequeue extrae y devuelve el primer elemento de la cola
// Si timeout > 0, usa BRPOP (blocking), de lo contrario usa RPOP
func (q *Queue) Dequeue(ctx context.Context, timeout time.Duration, dest interface{}) (bool, error) {
	var result interface{}
	var err error

	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		result, err = q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			if timeout > 0 {
				// Operación bloqueante con timeout
				return q.client.BRPop(ctx, timeout, q.Name).Result()
			} else {
				// Operación no bloqueante
				value, err := q.client.RPop(ctx, q.Name).Result()
				if err != nil {
					return nil, err
				}
				return []string{q.Name, value}, nil
			}
		})

		if err != nil {
			// ✅ Manejo específico de errores
			if circuitbreaker.IsCircuitOpenError(err) {
				if q.config.EnableCircuitBreakerLogging {
					q.logger.Warn("Dequeue blocked by circuit breaker", map[string]interface{}{
						"queue_name": q.Name,
						"cb_state":   q.circuitBreaker.GetState().String(),
						"timeout":    timeout.String(),
					})
				}
				return false, err
			}

			if err.Error() == "redis: nil" {
				// Queue vacía - no es realmente un error
				return false, nil
			}

			if q.config.EnableErrorLogging {
				q.logger.Error("Dequeue operation failed", map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"timeout":    timeout.String(),
				})
			}
			return false, err
		}
	} else {
		// Fallback sin circuit breaker para compatibilidad
		if timeout > 0 {
			result, err = q.client.BRPop(ctx, timeout, q.Name).Result()
		} else {
			value, err := q.client.RPop(ctx, q.Name).Result()
			if err != nil {
				if err.Error() == "redis: nil" {
					return false, nil // Cola vacía
				}
				if q.config.EnableErrorLogging {
					q.logger.Error("Dequeue operation failed", map[string]interface{}{
						"queue_name": q.Name,
						"error":      err.Error(),
						"timeout":    timeout.String(),
					})
				}
				return false, err
			}
			result = []string{q.Name, value}
		}

		if err != nil {
			if err.Error() == "redis: nil" {
				return false, nil // Cola vacía o timeout
			}
			if q.config.EnableErrorLogging {
				q.logger.Error("Dequeue operation failed", map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"timeout":    timeout.String(),
				})
			}
			return false, err
		}
	}

	// ✅ Deserializar resultado
	resultSlice, ok := result.([]string)
	if !ok || len(resultSlice) < 2 {
		err := fmt.Errorf("unexpected result format from Redis")
		if q.config.EnableErrorLogging {
			q.logger.Error("Invalid dequeue result format", map[string]interface{}{
				"queue_name": q.Name,
				"result":     result,
			})
		}
		return false, err
	}

	if err := json.Unmarshal([]byte(resultSlice[1]), dest); err != nil {
		if q.config.EnableErrorLogging {
			q.logger.Error("Failed to unmarshal queue item", map[string]interface{}{
				"queue_name": q.Name,
				"error":      err.Error(),
				"raw_data":   resultSlice[1],
			})
		}
		return false, fmt.Errorf("error unmarshaling queue item: %w", err)
	}

	// ✅ Log de éxito (solo si está habilitado)
	if q.config.EnableDetailedLogging {
		q.logger.Debug("Item dequeued successfully", map[string]interface{}{
			"queue_name": q.Name,
			"item_type":  fmt.Sprintf("%T", dest),
			"timeout":    timeout.String(),
		})
	}

	return true, nil
}

// Requeue vuelve a poner el item fallido al final de la cola para reintentos futuros
func (q *Queue) Requeue(ctx context.Context) func(item interface{}, err error) {
	return func(item interface{}, err error) {
		// ✅ Log estructurado del requeue
		if q.config.EnableDetailedLogging {
			q.logger.Info("Re-enqueuing failed item", map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"original_error": err.Error(),
				"operation":      "requeue",
			})
		}

		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			if q.config.EnableErrorLogging {
				q.logger.Error("Failed to re-enqueue item", map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"original_error": err.Error(),
					"enqueue_error":  enqueueErr.Error(),
					"operation":      "requeue",
				})
			}
		}
	}
}

// RequeueWithLimit vuelve a poner el item en la cola solo si no ha excedido el límite de intentos
func (q *Queue) RequeueWithLimit(ctx context.Context, maxAttempts int) func(item interface{}, err error) {
	return func(item interface{}, err error) {
		r, ok := item.(Retryable)
		if !ok {
			if q.config.EnableErrorLogging {
				q.logger.Error("Cannot requeue item: does not implement Retryable interface", map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"original_error": err.Error(),
					"operation":      "requeue_with_limit",
				})
			}
			return
		}

		attempts := r.GetAttempts() + 1
		r.SetAttempts(attempts)

		if maxAttempts > 0 && attempts > maxAttempts {
			// ✅ Log cuando se descarta definitivamente
			q.logger.Warn("Item discarded after max attempts", map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"max_attempts":   maxAttempts,
				"final_attempts": attempts,
				"original_error": err.Error(),
				"operation":      "discard_after_max_attempts",
			})
			// Aquí podrías moverlo a una dead letter queue, notificar, etc.
			return
		}

		// ✅ Log del requeue con límites
		if q.config.EnableDetailedLogging {
			q.logger.Info("Re-enqueuing failed item with attempt tracking", map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"attempt":        attempts,
				"max_attempts":   maxAttempts,
				"original_error": err.Error(),
				"operation":      "requeue_with_limit",
			})
		}

		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			if q.config.EnableErrorLogging {
				q.logger.Error("Failed to re-enqueue item with limit", map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"attempt":        attempts,
					"max_attempts":   maxAttempts,
					"original_error": err.Error(),
					"enqueue_error":  enqueueErr.Error(),
					"operation":      "requeue_with_limit",
				})
			}
		}
	}
}

// Length retorna el número de elementos en la cola
func (q *Queue) Length(ctx context.Context) (int64, error) {
	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		result, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return q.client.LLen(ctx, q.Name).Result()
		})
		if err != nil {
			if circuitbreaker.IsCircuitOpenError(err) && q.config.EnableCircuitBreakerLogging {
				q.logger.Warn("Length check blocked by circuit breaker", map[string]interface{}{
					"queue_name": q.Name,
					"cb_state":   q.circuitBreaker.GetState().String(),
				})
			} else if q.config.EnableErrorLogging {
				q.logger.Error("Length check failed", map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
				})
			}
			return 0, err
		}
		return result.(int64), nil
	}

	// Fallback sin circuit breaker
	length, err := q.client.LLen(ctx, q.Name).Result()
	if err != nil && q.config.EnableErrorLogging {
		q.logger.Error("Length check failed", map[string]interface{}{
			"queue_name": q.Name,
			"error":      err.Error(),
		})
	}
	return length, err
}

// IsEmpty verifica si la cola está vacía
func (q *Queue) IsEmpty(ctx context.Context) (bool, error) {
	size, err := q.Length(ctx)
	if err != nil {
		return false, err
	}
	return size == 0, nil
}

// Purge elimina todos los elementos de la cola
func (q *Queue) Purge(ctx context.Context) error {
	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		_, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, q.client.Del(ctx, q.Name).Err()
		})
		return err
	}

	// Fallback sin circuit breaker
	return q.client.Del(ctx, q.Name).Err()
}

// Peek obtiene hasta n elementos del frente de la cola sin eliminarlos
func (q *Queue) Peek(ctx context.Context, n int64, dest interface{}) error {
	var values []string
	var err error

	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		result, executeErr := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return q.client.LRange(ctx, q.Name, -n, -1).Result()
		})
		if executeErr != nil {
			return executeErr
		}
		values = result.([]string)
	} else {
		// Fallback sin circuit breaker
		values, err = q.client.LRange(ctx, q.Name, -n, -1).Result()
		if err != nil {
			return err
		}
	}

	// Deserializar resultados
	slicePtr, ok := dest.(*[]interface{})
	if !ok {
		return fmt.Errorf("dest debe ser *[]interface{}")
	}

	for _, v := range values {
		var item interface{}
		if err := json.Unmarshal([]byte(v), &item); err != nil {
			return err
		}
		*slicePtr = append(*slicePtr, item)
	}

	return nil
}

// Remove elimina la primera ocurrencia de un elemento igual al dado
func (q *Queue) Remove(ctx context.Context, item interface{}) error {
	jsonData, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("error marshaling item: %w", err)
	}

	// ✅ Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		_, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, q.client.LRem(ctx, q.Name, 1, jsonData).Err()
		})
		return err
	}

	// Fallback sin circuit breaker
	return q.client.LRem(ctx, q.Name, 1, jsonData).Err()
}

// GetCircuitBreakerState retorna el estado actual del circuit breaker (para observabilidad)
func (q *Queue) GetCircuitBreakerState() circuitbreaker.State {
	if q.circuitBreaker == nil {
		return circuitbreaker.StateClosed // Si no hay CB, consideramos que está "cerrado"
	}
	return q.circuitBreaker.GetState()
}

// IsCircuitBreakerEnabled verifica si el circuit breaker está habilitado
func (q *Queue) IsCircuitBreakerEnabled() bool {
	return q.circuitBreaker != nil
}

// Health verifica la salud de la conexión Redis
func (q *Queue) Health(ctx context.Context) error {
	// ✅ Usar circuit breaker si está disponible para health check
	if q.circuitBreaker != nil {
		_, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return q.client.Ping(ctx).Result()
		})
		return err
	}

	// Fallback sin circuit breaker
	return q.client.Ping(ctx).Err()
}

// Interfaz Retryable para compatibilidad con worker.go
type Retryable interface {
	GetAttempts() int
	SetAttempts(int)
}

// ✅ Helper functions para variables de entorno
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
