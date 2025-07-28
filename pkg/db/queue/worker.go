package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// Processor define la función que procesa los elementos de la cola
type Processor func(item interface{}) error

// WorkerCallbacks permite definir acciones en éxito y error
// OnSuccess: se llama cuando el procesamiento es exitoso
// OnError: se llama cuando se agotan los reintentos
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
}

// DefaultWorkerOptions retorna opciones razonables por defecto
func DefaultWorkerOptions() *WorkerOptions {
	return &WorkerOptions{
		PollInterval: 1 * time.Second,
		RetryCount:   3,
		RetryDelay:   500 * time.Millisecond,
		PanicHandler: func(err error) {
			log.Printf("⚠️ Worker panic: %v", err)
		},
		Callbacks: WorkerCallbacks{},
	}
}

// WorkerOptionsWithCallbacks retorna un WorkerOptions con opciones por defecto y los callbacks dados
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

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Printf("🛑 Worker stopped for queue: %s", q.Name)
				return
			default:
				q.processNextItem(ctx, processor, itemType, options)
			}
		}
	}()
}

func (q *Queue) processNextItem(
	ctx context.Context,
	processor Processor,
	itemType interface{},
	options *WorkerOptions,
) {
	defer func() {
		if r := recover(); r != nil {
			if options.PanicHandler != nil {
				options.PanicHandler(fmt.Errorf("%v", r))
			}
		}
	}()

	// Intento de obtener un elemento
	item := itemType // Creamos nueva instancia
	hasItem, err := q.Dequeue(ctx, options.PollInterval, &item)
	if err != nil {
		log.Printf("🚨 Queue error: %v", err)
		time.Sleep(options.PollInterval)
		return
	}
	if !hasItem {
		return // No hay elementos, reintentar
	}

	// Procesamiento con reintentos
	for i := 0; i <= options.RetryCount; i++ {
		err = processor(item)
		if err == nil {
			if options.Callbacks.OnSuccess != nil {
				options.Callbacks.OnSuccess(item)
			}
			return // Éxito
		}

		if i < options.RetryCount {
			log.Printf("🔄 Retry %d/%d for item: %v", i+1, options.RetryCount, err)
			time.Sleep(options.RetryDelay)
		}
	}

	log.Printf("❌ Failed processing after %d retries: %v", options.RetryCount, err)
	if options.Callbacks.OnError != nil {
		options.Callbacks.OnError(item, err)
	}
}

// Purge elimina todos los elementos de la cola.
func (q *Queue) Purge(ctx context.Context) error {
	return q.client.Del(ctx, q.Name).Err()
}

// Peek obtiene hasta n elementos del frente de la cola sin eliminarlos.
func (q *Queue) Peek(ctx context.Context, n int64, dest interface{}) error {
	values, err := q.client.LRange(ctx, q.Name, -n, -1).Result()
	if err != nil {
		return err
	}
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

// Remove elimina la primera ocurrencia de un elemento igual al dado.
func (q *Queue) Remove(ctx context.Context, item interface{}) error {
	jsonData, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("error marshaling item: %w", err)
	}
	return q.client.LRem(ctx, q.Name, 1, jsonData).Err()
}
