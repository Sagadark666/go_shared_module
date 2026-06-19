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

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/db/queue"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"

	"github.com/redis/go-redis/v9"
)

type DemoJob struct {
	ID       int
	Data     string
	Attempts int // Para contar los intentos de reprocesamiento
}

func (j *DemoJob) GetAttempts() int  { return j.Attempts }
func (j *DemoJob) SetAttempts(a int) { j.Attempts = a }

func main() {
	fmt.Println("🎯 Demo: Queue Package con Logging Integrado")
	fmt.Println()

	//  DEMO 1: Uso básico sin configuración (backward compatible)
	fmt.Println("📋 DEMO 1: Uso básico (backward compatible)")
	demoBasicUsage()
	fmt.Println()

	//  DEMO 2: Con logger personalizado y configuración avanzada
	fmt.Println("📋 DEMO 2: Con logger personalizado")
	demoWithCustomLogger()
	fmt.Println()

	//  DEMO 3: Workers con logging detallado
	fmt.Println("📋 DEMO 3: Workers con logging detallado")
	demoWorkerWithLogging()
	fmt.Println()

	//  DEMO 4: Variables de entorno para control
	fmt.Println("📋 DEMO 4: Control por variables de entorno")
	demoEnvironmentControl()
	fmt.Println()

	fmt.Println("✅ Demo completado!")
}

func demoBasicUsage() {
	fmt.Println("   🔧 Creando queue con configuración por defecto...")

	// Configuración de Redis
	redisAddr := getEnv("REDIS_ADDRESS", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDB := getEnvInt("REDIS_DB", 0)

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})
	defer client.Close()

	//  Uso básico - funciona igual que antes
	basicQueue := queue.New("demo-basic", client)

	ctx := context.Background()

	// Agregar algunos jobs
	jobs := []*DemoJob{
		{ID: 1, Data: "Send welcome email"},
		{ID: 2, Data: "Push notification"},
		{ID: 3, Data: "Generate report"},
	}

	fmt.Println("   📤 Enqueuing jobs...")
	for _, job := range jobs {
		if err := basicQueue.Enqueue(ctx, job); err != nil {
			log.Printf("Error enqueuing job: %v", err)
		}
	}

	// Verificar longitud
	length, _ := basicQueue.Length(ctx)
	fmt.Printf("   📊 Queue length: %d\n", length)

	// Procesar un job
	var job DemoJob
	hasItem, err := basicQueue.Dequeue(ctx, time.Second, &job)
	if err != nil {
		log.Printf("Error dequeuing: %v", err)
		return
	}
	if hasItem {
		fmt.Printf("   ✅ Processed job: %d - %s\n", job.ID, job.Data)
	}
}

func demoWithCustomLogger() {
	fmt.Println("   🔧 Creando queue con logger personalizado...")

	// Configuración de Redis
	redisAddr := getEnv("REDIS_ADDRESS", "localhost:6379")
	client := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer client.Close()

	//  Logger personalizado con campos específicos del servicio
	serviceLogger := logging.DefaultLogger.WithFields(map[string]interface{}{
		"service":    "payment-service",
		"version":    "1.2.3",
		"deployment": "production",
	})

	//  Configuración avanzada
	QueueRedisConfig := &queue.QueueRedisConfig{
		RedisClient:                 client,
		Logger:                      serviceLogger,
		ServiceName:                 "payment-service",
		ComponentName:               "transaction-queue",
		EnableDetailedLogging:       true, // Log operaciones exitosas
		EnableErrorLogging:          true, // Log errores
		EnableCircuitBreakerLogging: true, // Log circuit breaker events
		CircuitBreakerEnabled:       true,
	}

	advancedQueue := queue.NewQueue("demo-advanced", QueueRedisConfig)

	ctx := context.Background()

	// Agregar jobs con logging detallado
	jobs := []*DemoJob{
		{ID: 100, Data: "Process payment $100"},
		{ID: 101, Data: "Process refund $50"},
	}

	fmt.Println("   📤 Enqueuing jobs con logging detallado...")
	for _, job := range jobs {
		if err := advancedQueue.Enqueue(ctx, job); err != nil {
			fmt.Printf("Error enqueuing job: %v\n", err)
		}
	}

	// Procesar jobs
	for i := 0; i < 2; i++ {
		var job DemoJob
		hasItem, err := advancedQueue.Dequeue(ctx, time.Second, &job)
		if err != nil {
			fmt.Printf("Error dequeuing: %v\n", err)
			continue
		}
		if hasItem {
			fmt.Printf("   ✅ Processed: %d\n", job.ID)
		}
	}
}

func demoWorkerWithLogging() {
	fmt.Println("   🔧 Iniciando worker con logging detallado...")

	// Configuración de Redis
	redisAddr := getEnv("REDIS_ADDRESS", "localhost:6379")
	client := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer client.Close()

	// Queue para el worker
	workerQueue := queue.New("demo-worker", client)

	//  Worker options con logging
	workerOptions := &queue.WorkerOptions{
		PollInterval:        500 * time.Millisecond,
		RetryCount:          2,
		RetryDelay:          200 * time.Millisecond,
		EnableWorkerLogging: true, // Log eventos del worker
		EnableJobLogging:    true, // Log jobs individuales
		ServiceName:         "demo-service",
		Callbacks: queue.WorkerCallbacks{
			OnSuccess: func(item interface{}) {
				job := item.(*DemoJob)
				fmt.Printf("   ✅ Job completed successfully: %d\n", job.ID)
			},
			OnError: func(item interface{}, err error) {
				job := item.(*DemoJob)
				fmt.Printf("   ❌ Job failed permanently: %d - %v\n", job.ID, err)
			},
		},
	}

	// Procesador de jobs
	processor := func(item interface{}) error {
		job := item.(*DemoJob)
		fmt.Printf("   🔄 Processing job: %d\n", job.ID)

		// Simular fallo en job específico para mostrar reintentos
		if job.ID == 999 {
			return fmt.Errorf("simulated failure for job %d", job.ID)
		}

		// Simular procesamiento
		time.Sleep(100 * time.Millisecond)
		return nil
	}

	// Agregar jobs para procesar
	ctx := context.Background()
	jobs := []*DemoJob{
		{ID: 200, Data: "Send email"},
		{ID: 999, Data: "Will fail"},
		{ID: 201, Data: "Generate report"},
	}

	fmt.Println("   📤 Adding jobs to worker queue...")
	for _, job := range jobs {
		workerQueue.Enqueue(ctx, job)
	}

	// Iniciar worker
	workerCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	workerQueue.StartWorker(workerCtx, processor, &DemoJob{}, workerOptions)

	// Esperar a que procese
	fmt.Println("   ⏳ Esperando que el worker procese los jobs...")
	<-workerCtx.Done()
}

func demoEnvironmentControl() {
	fmt.Println("   🔧 Demostrando control por variables de entorno...")

	//  Simular diferentes configuraciones
	testConfigs := []struct {
		name string
		envs map[string]string
	}{
		{
			name: "Modo desarrollo (logs detallados)",
			envs: map[string]string{
				"SERVICE_NAME":                  "test-service",
				"QUEUE_ENABLE_DETAILED_LOGGING": "true",
				"QUEUE_ENABLE_WORKER_LOGGING":   "true",
				"QUEUE_ENABLE_JOB_LOGGING":      "true",
			},
		},
		{
			name: "Modo producción (solo errores)",
			envs: map[string]string{
				"SERVICE_NAME":                  "prod-service",
				"QUEUE_ENABLE_DETAILED_LOGGING": "false",
				"QUEUE_ENABLE_ERROR_LOGGING":    "true",
				"QUEUE_ENABLE_CB_LOGGING":       "true",
				"QUEUE_ENABLE_WORKER_LOGGING":   "false",
				"QUEUE_ENABLE_JOB_LOGGING":      "false",
			},
		},
	}

	redisAddr := getEnv("REDIS_ADDRESS", "localhost:6379")
	client := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer client.Close()

	for i, config := range testConfigs {
		fmt.Printf("   📋 %s:\n", config.name)

		// Configurar variables de entorno
		for key, value := range config.envs {
			os.Setenv(key, value)
		}

		// Crear queue que usará las variables de entorno
		testQueue := queue.New(fmt.Sprintf("demo-env-%d", i), client)

		ctx := context.Background()

		// Operación exitosa
		job := &DemoJob{ID: 300 + i, Data: "test"}
		testQueue.Enqueue(ctx, job)

		var processedJob DemoJob
		testQueue.Dequeue(ctx, time.Millisecond*100, &processedJob)

		fmt.Printf("      ✅ Queue configurada con env vars\n")

		// Limpiar variables de entorno
		for key := range config.envs {
			os.Unsetenv(key)
		}
	}
}

// Helper functions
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
