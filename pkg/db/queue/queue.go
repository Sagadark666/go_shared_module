package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// Queue representa una cola Redis con funcionalidades esenciales
type Queue struct {
	Name   string
	client *redis.Client
}

type Retryable interface {
	GetAttempts() int
	SetAttempts(int)
}

// New crea una nueva instancia de cola
func New(name string, client *redis.Client) *Queue {
	return &Queue{
		Name:   fmt.Sprintf("queue:%s", name),
		client: client,
	}
}

// Enqueue añade un elemento a la cola
func (q *Queue) Enqueue(ctx context.Context, item interface{}) error {
	jsonData, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("error marshaling queue item: %w", err)
	}
	return q.client.LPush(ctx, q.Name, jsonData).Err()
}

// Dequeue obtiene un elemento de la cola (bloqueante)
func (q *Queue) Dequeue(ctx context.Context, timeout time.Duration, dest interface{}) (bool, error) {
	result, err := q.client.BRPop(ctx, timeout, q.Name).Result()
	if err == redis.Nil {
		return false, nil // Timeout, no hay elementos
	}
	if err != nil {
		return false, err
	}

	// result[0] = nombre de la cola, result[1] = valor
	return true, json.Unmarshal([]byte(result[1]), dest)
}

// OnErrorRequeue vuelve a poner el item fallido al final de la cola para reintentos futuros.
func (q *Queue) Requeue(ctx context.Context) func(item interface{}, err error) {
	return func(item interface{}, err error) {
		log.Printf("🔁 Re-enqueuing failed item: %v (error: %v)", item, err)
		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			log.Printf("🚨 Failed to re-enqueue item: %v", enqueueErr)
		}
	}
}

func (q *Queue) RequeueWithLimit(ctx context.Context, maxAttempts int) func(item interface{}, err error) {
	return func(item interface{}, err error) {
		r, ok := item.(Retryable)
		if !ok {
			log.Printf("❌ No se pudo hacer requeue: el item no implementa Retryable (%T)", item)
			return
		}
		attempts := r.GetAttempts() + 1
		r.SetAttempts(attempts)
		if maxAttempts > 0 && attempts > maxAttempts {
			log.Printf("🚫 Trabajo descartado tras %d intentos: %+v", maxAttempts, item)
			// Aquí podrías moverlo a una dead letter queue, notificar, etc.
			return
		}
		log.Printf("🔁 Re-enqueuing failed item (attempt %d/%d): %+v (error: %v)", attempts, maxAttempts, item, err)
		if enqueueErr := q.Enqueue(ctx, item); enqueueErr != nil {
			log.Printf("🚨 Failed to re-enqueue item: %v", enqueueErr)
		}
	}
}

// Length obtiene el tamaño actual de la cola
func (q *Queue) Length(ctx context.Context) (int64, error) {
	return q.client.LLen(ctx, q.Name).Result()
}
