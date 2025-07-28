package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"shared-module/pkg/db/queue"

	"github.com/redis/go-redis/v9"
)

type DemoJob struct {
	ID      int
	Data    string
	Attempts int // Para contar los intentos de reprocesamiento
}

func (j *DemoJob) GetAttempts() int      { return j.Attempts }
func (j *DemoJob) SetAttempts(a int)     { j.Attempts = a }

func main() {
	log.Println("🚀 Demo Queue: Iniciando demo de worker y cola Redis...")

	// Configuración de Redis
	redisAddr := getEnv("REDIS_ADDRESS", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDB := getEnvInt("REDIS_DB", 0)

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})
	ctx := context.Background()

	q := queue.New("demo-jobs", client)

	// Encolar algunos trabajos de ejemplo
	for i := 1; i <= 5; i++ {
		job := DemoJob{ID: i, Data: fmt.Sprintf("Payload %d", i)}
		if err := q.Enqueue(ctx, job); err != nil {
			log.Fatalf("❌ Error encolando trabajo: %v", err)
		}
		log.Printf("✅ Trabajo encolado: %+v", job)
	}

	// Definir el procesador de trabajos
	processor := func(item interface{}) error {
		job, ok := item.(*DemoJob)
		if !ok {
			return fmt.Errorf("tipo inesperado: %T", item)
		}
		log.Printf("🔨 Procesando trabajo: %+v", job)
		if job.ID == 3 {
			return fmt.Errorf("fallo simulado para el trabajo %d", job.ID)
		}
		time.Sleep(1 * time.Second)
		return nil
	}

	// Opciones del worker: reencolar en error con límite de intentos
	opts := queue.DefaultWorkerOptions()
	opts.Callbacks.OnError = q.RequeueWithLimit(ctx, 3) // Máximo 3 intentos
	opts.Callbacks.OnSuccess = func(item interface{}) {
		log.Printf("🎉 Trabajo procesado con éxito: %+v", item)
	}

	// Iniciar el worker
	q.StartWorker(ctx, processor, &DemoJob{}, opts)

	// Esperar señal de salida para terminar el demo
	waitForExit()
	log.Println("👋 Demo finalizado.")
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func waitForExit() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
}
