package queue

import (
	"context"
	"fmt"
	"log"
	sharedConfig "dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/config"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
)

// Processor define la función que procesa los elementos de la cola
// Recibe un puntero al item para permitir modificaciones durante el procesamiento
type Processor func(item interface{}) error

// WorkerCallbacks permite definir acciones en éxito y error
// OnSuccess: se llama cuando el procesamiento es exitoso (recibe puntero al item modificado)
// OnError: se llama cuando se agotan los reintentos (recibe puntero al item e error)
// Todas son opcionales
type WorkerCallbacks struct {
	OnSuccess func(item interface{})
	OnError   func(item interface{}, err error)
}

// WorkerOptions configura el comportamiento del worker
type WorkerOptions struct {
	PollInterval time.Duration   // Intervalo entre intentos
	RetryCount   int             // Intentos antes de descartar
	RetryDelay   time.Duration   // Tiempo entre reintentos
	PanicHandler func(error)     // Manejo de pánicos
	Callbacks    WorkerCallbacks // Callbacks de éxito y error

	// ✅ Logging configuración (opcional)
	Logger              *logging.Logger // Logger personalizado (opcional)
	ServiceName         string          // Nombre del servicio
	EnableWorkerLogging bool            // Log de eventos del worker
	EnableJobLogging    bool            // Log de jobs individuales
}

// DefaultWorkerOptions retorna opciones razonables por defecto
func DefaultWorkerOptions() *WorkerOptions {
	return &WorkerOptions{
		PollInterval: 1 * time.Second,
		RetryCount:   3,
		RetryDelay:   500 * time.Millisecond,
		PanicHandler: func(err error) {
			// ✅ Usar logging estructurado por defecto - fallback a log.Printf para compatibilidad
			if logger := logging.DefaultLogger; logger != nil {
				logger.WithFields(map[string]interface{}{
					"error":     err.Error(),
					"component": "queue-worker",
					"handler":   "default",
				}).Error("Worker panic in default handler")
			} else {
				log.Printf("⚠️ Worker panic: %v", err)
			}
		},
		Callbacks: WorkerCallbacks{},

		// ✅ Configuración de logging con variables de entorno
		ServiceName:         sharedConfig.GetEnv("SERVICE_NAME", "unknown"),
		EnableWorkerLogging: sharedConfig.GetEnv("QUEUE_ENABLE_WORKER_LOGGING", "true") == "true",
		EnableJobLogging:    sharedConfig.GetEnv("QUEUE_ENABLE_JOB_LOGGING", "false") == "true",
	}
}

// WorkerOptionsWithCallbacks retorna un WorkerOptions con opciones por defecto y los callbacks dados
// Los callbacks reciben punteros a los items para acceder a modificaciones del processor
func WorkerOptionsWithCallbacks(onSuccess func(item interface{}), onError func(item interface{}, err error)) *WorkerOptions {
	opts := DefaultWorkerOptions()
	opts.Callbacks = WorkerCallbacks{
		OnSuccess: onSuccess,
		OnError:   onError,
	}
	return opts
}

// StartWorker inicia un worker para procesar la cola automáticamente
func (q *Queue) StartWorker(
	ctx context.Context,
	processor Processor,
	itemType interface{}, // Ej: &MyJob{}
	options *WorkerOptions,
) {
	if options == nil {
		options = DefaultWorkerOptions()
	}

	// ✅ Resolver logger para el worker
	workerLogger := options.Logger
	if workerLogger == nil {
		workerLogger = q.logger.WithFields(map[string]interface{}{
			"component": "queue-worker",
		})
	}

	go func() {
		workerID := fmt.Sprintf("worker_%d", time.Now().UnixNano())

		// ✅ Log de inicio del worker
		if options.EnableWorkerLogging {
			workerLogger.WithFields(map[string]interface{}{
				"queue_name":    q.Name,
				"worker_id":     workerID,
				"poll_interval": options.PollInterval.String(),
				"retry_count":   options.RetryCount,
				"retry_delay":   options.RetryDelay.String(),
			}).Info("Worker started")
		}

		defer func() {
			if options.EnableWorkerLogging {
				workerLogger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"worker_id":  workerID,
				}).Info("Worker stopped")
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				q.processNextItem(ctx, processor, itemType, options, workerLogger, workerID)
			}
		}
	}()
}

func (q *Queue) processNextItem(
	ctx context.Context,
	processor Processor,
	itemType interface{},
	options *WorkerOptions,
	workerLogger *logging.Logger,
	workerID string,
) {
	defer func() {
		if r := recover(); r != nil {
			panicErr := fmt.Errorf("worker panic: %v", r)

			// ✅ Log detallado del panic
			workerLogger.WithFields(map[string]interface{}{
				"queue_name":  q.Name,
				"worker_id":   workerID,
				"panic_value": r,
				"error":       panicErr.Error(),
			}).Error("Worker panic recovered")

			if options.PanicHandler != nil {
				options.PanicHandler(panicErr)
			}
		}
	}()

	// ✅ Verificar estado del circuit breaker antes de procesar
	if q.circuitBreaker != nil {
		state := q.circuitBreaker.GetState()
		if state == circuitbreaker.StateOpen {
			if options.EnableWorkerLogging {
				workerLogger.WithFields(map[string]interface{}{
					"queue_name":   q.Name,
					"worker_id":    workerID,
					"cb_state":     state.String(),
					"backoff_time": (options.PollInterval * 2).String(),
				}).Warn("Circuit breaker open, backing off")
			}
			time.Sleep(options.PollInterval * 2) // Backoff más largo cuando circuit está abierto
			return
		}
	}

	// ✅ Intentar dequeue
	item := itemType // Creamos nueva instancia
	start := time.Now()
	hasItem, err := q.Dequeue(ctx, options.PollInterval, item)
	dequeueTime := time.Since(start)

	if err != nil {
		// ✅ El error ya se loggeó en Dequeue, aquí solo manejamos circuit breaker
		if q.circuitBreaker != nil {
			state := q.circuitBreaker.GetState()
			if state == circuitbreaker.StateOpen && options.EnableWorkerLogging {
				workerLogger.WithFields(map[string]interface{}{
					"queue_name": q.Name,
					"worker_id":  workerID,
					"cb_state":   state.String(),
				}).Warn("Circuit breaker opened during dequeue")
				time.Sleep(options.PollInterval * 2)
				return
			}
		}
		time.Sleep(options.PollInterval)
		return
	}

	if !hasItem {
		return // No hay elementos, reintentar
	}

	// ✅ Log de job encontrado
	if options.EnableJobLogging {
		workerLogger.WithFields(map[string]interface{}{
			"queue_name":       q.Name,
			"worker_id":        workerID,
			"job_type":         fmt.Sprintf("%T", item),
			"dequeue_duration": dequeueTime.String(),
		}).Debug("Processing job started")
	}

	// ✅ Procesamiento con reintentos
	var processingErr error
	processingStart := time.Now()

	for attempt := 0; attempt <= options.RetryCount; attempt++ {
		attemptStart := time.Now()
		processingErr = processor(item) // ✅ Pasar puntero para permitir modificaciones
		attemptDuration := time.Since(attemptStart)

		if processingErr == nil {
			// ✅ Éxito
			totalDuration := time.Since(processingStart)

			if options.EnableJobLogging {
				workerLogger.WithFields(map[string]interface{}{
					"queue_name":       q.Name,
					"worker_id":        workerID,
					"job_type":         fmt.Sprintf("%T", item),
					"attempt":          attempt + 1,
					"attempt_duration": attemptDuration.String(),
					"total_duration":   totalDuration.String(),
					"dequeue_duration": dequeueTime.String(),
				}).Info("Job processed successfully")
			}

			if options.Callbacks.OnSuccess != nil {
				options.Callbacks.OnSuccess(item) // ✅ Pasar puntero con modificaciones
			}
			return // Éxito
		}

		// ✅ Error en intento
		if attempt < options.RetryCount {
			if options.EnableJobLogging {
				workerLogger.WithFields(map[string]interface{}{
					"queue_name":       q.Name,
					"worker_id":        workerID,
					"job_type":         fmt.Sprintf("%T", item),
					"attempt":          attempt + 1,
					"max_attempts":     options.RetryCount + 1,
					"error":            processingErr.Error(),
					"attempt_duration": attemptDuration.String(),
					"retry_delay":      options.RetryDelay.String(),
				}).Warn("Job processing failed, retrying")
			}
			time.Sleep(options.RetryDelay)
		}
	}

	// ✅ Falló definitivamente
	totalDuration := time.Since(processingStart)
	workerLogger.WithFields(map[string]interface{}{
		"queue_name":       q.Name,
		"worker_id":        workerID,
		"job_type":         fmt.Sprintf("%T", item),
		"total_attempts":   options.RetryCount + 1,
		"final_error":      processingErr.Error(),
		"total_duration":   totalDuration.String(),
		"dequeue_duration": dequeueTime.String(),
	}).Error("Job processing failed after all retries")

	if options.Callbacks.OnError != nil {
		options.Callbacks.OnError(item, processingErr) // ✅ Pasar puntero con contexto
	}
}
