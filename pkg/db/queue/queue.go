package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Sagadark666/go_shared_module/pkg/circuitbreaker"
	sharedConfig "github.com/Sagadark666/go_shared_module/pkg/config"
	"github.com/Sagadark666/go_shared_module/pkg/logging"

	"github.com/redis/go-redis/v9"
)

// Queue representa una cola FIFO usando Redis
type Queue struct {
	Name           string
	client         *redis.Client
	circuitBreaker *circuitbreaker.Breaker
	logger         *logging.Logger   //  Logger integrado
	config         *QueueRedisConfig //  Configuración
}

// QueueRedisConfig configura el comportamiento de la cola
type QueueRedisConfig struct {
	// Redis connection
	RedisClient *redis.Client

	//  Logging configuration (opcional)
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
	return NewQueue(name, &QueueRedisConfig{
		RedisClient:                 client,
		ServiceName:                 sharedConfig.GetEnv("SERVICE_NAME", "unknown"),
		ComponentName:               "queue",
		EnableDetailedLogging:       sharedConfig.GetEnv("QUEUE_ENABLE_DETAILED_LOGGING", "false") == "true",
		EnableErrorLogging:          sharedConfig.GetEnv("QUEUE_ENABLE_ERROR_LOGGING", "true") == "true",
		EnableCircuitBreakerLogging: sharedConfig.GetEnv("QUEUE_ENABLE_CB_LOGGING", "true") == "true",
		CircuitBreakerEnabled:       true,
		CircuitBreakerMaxFailures:   3,
		CircuitBreakerTimeout:       5 * time.Second,
		CircuitBreakerResetTimeout:  15 * time.Second,
	})
}

// NewQueue crea una nueva instancia de cola con circuit breaker transparente
func NewQueue(name string, config *QueueRedisConfig) *Queue {
	if config == nil {
		config = &QueueRedisConfig{
			ServiceName:                 sharedConfig.GetEnv("SERVICE_NAME", "unknown"),
			ComponentName:               "queue",
			EnableDetailedLogging:       sharedConfig.GetEnv("QUEUE_ENABLE_DETAILED_LOGGING", "false") == "true",
			EnableErrorLogging:          sharedConfig.GetEnv("QUEUE_ENABLE_ERROR_LOGGING", "true") == "true",
			EnableCircuitBreakerLogging: sharedConfig.GetEnv("QUEUE_ENABLE_CB_LOGGING", "true") == "true",
			CircuitBreakerEnabled:       true,
			CircuitBreakerMaxFailures:   3,
			CircuitBreakerTimeout:       5 * time.Second,
			CircuitBreakerResetTimeout:  15 * time.Second,
		}
	}

	queueName := name
	if name != "" && !strings.HasPrefix(name, "queue:") {
		queueName = fmt.Sprintf("queue:%s", name)
	}

	queue := &Queue{
		Name:   queueName,
		client: config.RedisClient,
		config: config,
		logger: resolveLogger(config), //  Resolver logger
	}

	//  Log de inicialización (siempre útil)
	queue.logger.WithFields(map[string]interface{}{
		"queue_name":       queueName,
		"circuit_breaker":  config.CircuitBreakerEnabled,
		"detailed_logging": config.EnableDetailedLogging,
		"error_logging":    config.EnableErrorLogging,
		"cb_logging":       config.EnableCircuitBreakerLogging,
	}).Info("Queue initialized")

	//  Inicializar circuit breaker transparentemente si está habilitado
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
			queue.logger.WithFields(map[string]interface{}{
				"queue_name":    queueName,
				"cb_name":       cbConfig.Name,
				"max_failures":  cbConfig.MaxFailures,
				"timeout":       cbConfig.Timeout.String(),
				"reset_timeout": cbConfig.ResetTimeout.String(),
			}).Info("Circuit breaker configured")
		}
	}

	return queue
}

// Resolver logger con fallback
func resolveLogger(config *QueueRedisConfig) *logging.Logger {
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
	if err := q.validateName(); err != nil {
		return err
	}
	jsonData, err := json.Marshal(item)
	if err != nil {
		//  Log de error de serialización
		if q.config.EnableErrorLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name": q.Name,
				"error":      err.Error(),
				"item_type":  fmt.Sprintf("%T", item),
			}).Error("Failed to marshal queue item")
		}
		return fmt.Errorf("error marshaling queue item: %w", err)
	}

	//  Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		_, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return nil, q.client.LPush(ctx, q.Name, jsonData).Err()
		})

		if err != nil {
			//  Log específico según el tipo de error
			if circuitbreaker.IsCircuitOpenError(err) {
				if q.config.EnableCircuitBreakerLogging {
					q.logger.WithFields(map[string]interface{}{
						"queue_name": q.Name,
						"cb_state":   q.circuitBreaker.GetState().String(),
						"item_type":  fmt.Sprintf("%T", item),
					}).Warn("Enqueue blocked by circuit breaker")
				}
			} else if q.config.EnableErrorLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"item_type":  fmt.Sprintf("%T", item),
				}).Error("Enqueue operation failed")
			}
			return err
		}

		//  Log de éxito (solo si está habilitado)
		if q.config.EnableDetailedLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name": q.Name,
				"item_type":  fmt.Sprintf("%T", item),
			}).Debug("Item enqueued successfully")
		}
		return nil
	}

	// Fallback sin circuit breaker para compatibilidad
	err = q.client.LPush(ctx, q.Name, jsonData).Err()
	if err != nil && q.config.EnableErrorLogging {
		q.logger.WithFields(map[string]interface{}{
			"queue_name": q.Name,
			"error":      err.Error(),
			"item_type":  fmt.Sprintf("%T", item),
		}).Error("Enqueue operation failed")
	}
	return err
}

// Dequeue extrae y devuelve el primer elemento de la cola
// Si timeout > 0, usa BRPOP (blocking), de lo contrario usa RPOP
func (q *Queue) Dequeue(ctx context.Context, timeout time.Duration, dest interface{}) (bool, error) {
	if err := q.validateName(); err != nil {
		return false, err
	}
	var result interface{}
	var err error

	//  Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		result, err = q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			if timeout > 0 {
				// Operación bloqueante con timeout
				res, redisErr := q.client.BRPop(ctx, timeout, q.Name).Result()
				if redisErr != nil {
					if redisErr == redis.Nil {
						return nil, nil // ← Retornar nil sin error
					}
					// Error real de Redis (conexión, timeout, etc)
					return nil, redisErr
				}
				return res, nil
			} else {
				// Operación no bloqueante
				value, redisErr := q.client.RPop(ctx, q.Name).Result()
				if redisErr != nil {
					if redisErr == redis.Nil {
						return nil, nil // ← Retornar nil sin error
					}
					// Error real de Redis (conexión, timeout, etc)
					return nil, redisErr
				}
				return []string{q.Name, value}, nil
			}
		})

		if err != nil {
			//  Manejo específico de errores
			if circuitbreaker.IsCircuitOpenError(err) {
				if q.config.EnableCircuitBreakerLogging {
					q.logger.WithFields(map[string]interface{}{
						"queue_name": q.Name,
						"cb_state":   q.circuitBreaker.GetState().String(),
						"timeout":    timeout.String(),
					}).Warn("Dequeue blocked by circuit breaker")
				}
				return false, err
			}

			if q.config.EnableErrorLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"timeout":    timeout.String(),
				}).Error("Dequeue operation failed")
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
					q.logger.WithFields(map[string]interface{}{
						"queue_name": q.Name,
						"error":      err.Error(),
						"timeout":    timeout.String(),
					}).Error("Dequeue operation failed")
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
				q.logger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
					"timeout":    timeout.String(),
				}).Error("Dequeue operation failed")
			}
			return false, err
		}
	}

	if result == nil {
		return false, nil
	}

	//  Deserializar resultado
	resultSlice, ok := result.([]string)
	if !ok || len(resultSlice) < 2 {
		err := fmt.Errorf("unexpected result format from Redis")
		if q.config.EnableErrorLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name": q.Name,
				"result":     result,
			}).Error("Invalid dequeue result format")
		}
		return false, err
	}

	if err := json.Unmarshal([]byte(resultSlice[1]), dest); err != nil {
		if q.config.EnableErrorLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name": q.Name,
				"error":      err.Error(),
				"raw_data":   resultSlice[1],
			}).Error("Failed to unmarshal queue item")
		}
		return false, fmt.Errorf("error unmarshaling queue item: %w", err)
	}

	//  Log de éxito (solo si está habilitado)
	if q.config.EnableDetailedLogging {
		q.logger.WithFields(map[string]interface{}{
			"queue_name": q.Name,
			"item_type":  fmt.Sprintf("%T", dest),
			"timeout":    timeout.String(),
		}).Debug("Item dequeued successfully")
	}

	return true, nil
}

// Requeue vuelve a poner el item fallido al final de la cola para reintentos futuros
func (q *Queue) Requeue(ctx context.Context) func(item interface{}, err error) {
	return func(item interface{}, err error) {
		//  Log estructurado del requeue
		if q.config.EnableDetailedLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"original_error": err.Error(),
				"operation":      "requeue",
			}).Info("Re-enqueuing failed item")
		}

		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			if q.config.EnableErrorLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"original_error": err.Error(),
					"enqueue_error":  enqueueErr.Error(),
					"operation":      "requeue",
				}).Error("Failed to re-enqueue item")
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
				q.logger.WithFields(map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"original_error": err.Error(),
					"operation":      "requeue_with_limit",
				}).Error("Cannot requeue item: does not implement Retryable interface")
			}
			return
		}

		attempts := r.GetAttempts() + 1
		r.SetAttempts(attempts)

		if maxAttempts > 0 && attempts > maxAttempts {
			//  Log cuando se descarta definitivamente
			q.logger.WithFields(map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"max_attempts":   maxAttempts,
				"final_attempts": attempts,
				"original_error": err.Error(),
				"operation":      "discard_after_max_attempts",
			}).Warn("Item discarded after max attempts")
			// Aquí podrías moverlo a una dead letter queue, notificar, etc.
			return
		}

		//  Log del requeue con límites
		if q.config.EnableDetailedLogging {
			q.logger.WithFields(map[string]interface{}{
				"queue_name":     q.Name,
				"item_type":      fmt.Sprintf("%T", item),
				"attempt":        attempts,
				"max_attempts":   maxAttempts,
				"original_error": err.Error(),
				"operation":      "requeue_with_limit",
			}).Info("Re-enqueuing failed item with attempt tracking")
		}

		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			if q.config.EnableErrorLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name":     q.Name,
					"item_type":      fmt.Sprintf("%T", item),
					"attempt":        attempts,
					"max_attempts":   maxAttempts,
					"original_error": err.Error(),
					"enqueue_error":  enqueueErr.Error(),
					"operation":      "requeue_with_limit",
				}).Error("Failed to re-enqueue item with limit")
			}
		}
	}
}

// Length retorna el número de elementos en la cola
func (q *Queue) Length(ctx context.Context) (int64, error) {
	if err := q.validateName(); err != nil {
		return 0, err
	}
	//  Usar circuit breaker si está disponible
	if q.circuitBreaker != nil {
		result, err := q.circuitBreaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
			return q.client.LLen(ctx, q.Name).Result()
		})
		if err != nil {
			if circuitbreaker.IsCircuitOpenError(err) && q.config.EnableCircuitBreakerLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"cb_state":   q.circuitBreaker.GetState().String(),
				}).Warn("Length check blocked by circuit breaker")
			} else if q.config.EnableErrorLogging {
				q.logger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"error":      err.Error(),
				}).Error("Length check failed")
			}
			return 0, err
		}
		return result.(int64), nil
	}

	// Fallback sin circuit breaker
	length, err := q.client.LLen(ctx, q.Name).Result()
	if err != nil && q.config.EnableErrorLogging {
		q.logger.WithFields(map[string]interface{}{
			"queue_name": q.Name,
			"error":      err.Error(),
		}).Error("Length check failed")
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
	if err := q.validateName(); err != nil {
		return err
	}
	//  Usar circuit breaker si está disponible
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
	if err := q.validateName(); err != nil {
		return err
	}
	var values []string
	var err error

	//  Usar circuit breaker si está disponible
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
	if err := q.validateName(); err != nil {
		return err
	}
	jsonData, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("error marshaling item: %w", err)
	}

	//  Usar circuit breaker si está disponible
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
	if err := q.validateName(); err != nil {
		return err
	}
	//  Usar circuit breaker si está disponible para health check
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

// Constructors retain their pointer-only API; operations report invalid names.
func (q *Queue) validateName() error {
	if q.Name == "" {
		return fmt.Errorf("queue name must not be empty")
	}
	return nil
}
