package queue

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"time"

	sharedConfig "github.com/Sagadark666/go_shared_module/pkg/config"
	"github.com/Sagadark666/go_shared_module/pkg/logging"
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

	//  Logging configuración (opcional)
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
			//  Usar logging estructurado por defecto - fallback a log.Printf para compatibilidad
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

		//  Configuración de logging con variables de entorno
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
	q.StartWorkerWithDone(ctx, processor, itemType, options)
}

// StartWorkerWithDone starts a legacy worker and closes its result channel only
// after processing and callbacks have returned. Cancel ctx to stop admission and
// waits; the context-less Processor cannot be forcibly interrupted. itemType must
// be a pointer prototype; its type, not its contents, is used for each job.
func (q *Queue) StartWorkerWithDone(ctx context.Context, processor Processor, itemType interface{}, options *WorkerOptions) <-chan struct{} {
	if options == nil {
		options = DefaultWorkerOptions()
	}

	// Snapshot options so normalization does not mutate caller-owned settings.
	workerOptions := *options
	options = &workerOptions
	if options.PollInterval <= 0 {
		options.PollInterval = time.Second
	}
	done := make(chan struct{})

	//  Resolver logger para el worker
	workerLogger := options.Logger
	if workerLogger == nil {
		workerLogger = q.logger.WithFields(map[string]interface{}{
			"component": "queue-worker",
		})
	}

	go func() {
		defer close(done)
		if err := q.validateName(); err != nil {
			workerLogger.Error("Cannot start worker: %v", err)
			return
		}
		if _, err := newWorkerItem(itemType); err != nil {
			workerLogger.Error("Cannot start worker: %v", err)
			return
		}
		if processor == nil {
			workerLogger.Error("Cannot start worker: processor is nil")
			return
		}
		workerID := fmt.Sprintf("worker_%d", time.Now().UnixNano())

		//  Log de inicio del worker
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
	return done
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

			//  Log detallado del panic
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

	if ctx.Err() != nil {
		return
	}
	item, err := newWorkerItem(itemType)
	if err != nil {
		workerLogger.Error("Cannot decode worker item: %v", err)
		return
	}
	start := time.Now()
	// Use nonblocking RPOP and cancelable idle waits. Removal is still destructive.
	// Always submit through Dequeue's breaker: it owns half-open admission.
	hasItem, err := q.Dequeue(ctx, 0, item)
	dequeueTime := time.Since(start)
	if err != nil || !hasItem {
		waitForWorker(ctx, options.PollInterval)
		return
	}
	if ctx.Err() != nil {
		return
	}

	//  Log de job encontrado
	if options.EnableJobLogging {
		workerLogger.WithFields(map[string]interface{}{
			"queue_name":       q.Name,
			"worker_id":        workerID,
			"job_type":         fmt.Sprintf("%T", item),
			"dequeue_duration": dequeueTime.String(),
		}).Debug("Processing job started")
	}

	//  Procesamiento con reintentos
	var processingErr error
	processingStart := time.Now()

	for attempt := 0; attempt <= options.RetryCount; attempt++ {
		if ctx.Err() != nil {
			return
		}
		attemptStart := time.Now()
		processingErr = processor(item) //  Pasar puntero para permitir modificaciones
		attemptDuration := time.Since(attemptStart)

		if processingErr == nil {
			//  Éxito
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
				options.Callbacks.OnSuccess(item) //  Pasar puntero con modificaciones
			}
			return // Éxito
		}

		//  Error en intento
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
			if !waitForWorker(ctx, options.RetryDelay) {
				return
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	//  Falló definitivamente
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
		options.Callbacks.OnError(item, processingErr) //  Pasar puntero con contexto
	}
}

// newWorkerItem creates a zero-valued destination, including pointer-to-map,
// pointer-to-slice, pointer-to-interface and custom UnmarshalJSON destinations.
func newWorkerItem(prototype interface{}) (interface{}, error) {
	t := reflect.TypeOf(prototype)
	if t == nil || t.Kind() != reflect.Pointer {
		return nil, fmt.Errorf("worker item type must be a pointer")
	}
	return reflect.New(t.Elem()).Interface(), nil
}

func waitForWorker(ctx context.Context, delay time.Duration) bool {
	if ctx.Err() != nil {
		return false
	}
	if delay <= 0 {
		return true
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}
