package mongoqueue

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// =============================================================================
// CONSTANTES Y MODELOS
// =============================================================================

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	StatusDeadLetter = "dead_letter"

	DefaultCollection = "solicitudes"
	DefaultDLQ        = "solicitudes_dlq"
)

type WorkerCallbacks struct {
	OnSuccess func(job *Job)
	OnError   func(job *Job, err error)
}

// Job representa un trabajo en la cola.
// Sus tags BSON aseguran una serialización correcta con el driver oficial.
type Job struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Type         string             `bson:"type"`
	Payload      bson.M             `bson:"payload"`
	Status       string             `bson:"status"`
	CreatedAt    time.Time          `bson:"created_at"`
	StartedAt    *time.Time         `bson:"started_at,omitempty"`
	FinishedAt   *time.Time         `bson:"finished_at,omitempty"`
	LockUntil    time.Time          `bson:"lock_until"`
	Retries      int                `bson:"retries"`
	ErrorMessage string             `bson:"error_message,omitempty"`
}

// ProcessorFunc es la firma que el usuario debe implementar para procesar trabajos.
type ProcessorFunc func(ctx context.Context, job *Job) error

// Config define los parámetros de comportamiento de la cola.
type Config struct {
	// DB es la base de datos de MongoDB ya conectada.
	// Se espera que venga del inicializador (Paso 1).
	DB                *mongo.Database
	CollectionName    string
	DLQCollectionName string

	WorkerCount  int
	LockDuration time.Duration
	MaxRetries   int
	BackoffUnit  time.Duration
	PollInterval time.Duration
	Logger       *logging.Logger
}

// Queue es el gestor principal de la cola de trabajos.
type Queue struct {
	db        *mongo.Database
	mainColl  *mongo.Collection
	dlqColl   *mongo.Collection
	config    Config
	processor ProcessorFunc

	wg     sync.WaitGroup
	cancel context.CancelFunc
	ctx    context.Context
}

// =============================================================================
// INICIALIZACIÓN
// =============================================================================

// New crea una nueva instancia de la cola persistente.
func New(cfg Config, processor ProcessorFunc) (*Queue, error) {
	if cfg.DB == nil {
		return nil, errors.New("mongo database instance is required")
	}
	if cfg.WorkerCount <= 0 {
		cfg.WorkerCount = 1
	}
	if cfg.LockDuration <= 0 {
		cfg.LockDuration = 5 * time.Minute
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 2 * time.Second
	}

	if cfg.BackoffUnit <= 0 {
		cfg.BackoffUnit = time.Minute // Por defecto, minutos (producción)
	}

	if cfg.CollectionName == "" {
		cfg.CollectionName = DefaultCollection
	}
	if cfg.Logger == nil {
		cfg.Logger = logging.FromContext(context.Background())
	}

	ctx, cancel := context.WithCancel(context.Background())

	mainColl := cfg.DB.Collection(cfg.CollectionName)
	var dlqColl *mongo.Collection
	if cfg.DLQCollectionName != "" {
		dlqColl = cfg.DB.Collection(cfg.DLQCollectionName)
	}

	return &Queue{
		db:        cfg.DB,
		mainColl:  mainColl,
		dlqColl:   dlqColl,
		config:    cfg,
		processor: processor,
		cancel:    cancel,
		ctx:       ctx,
	}, nil
}

// EnsureIndexes crea los índices necesarios para rendimiento y FIFO estricto.
// Debe ejecutarse UNA VEZ al desplegar o migrar la aplicación.
func (q *Queue) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			// ÍNDICE FIFO (Regla ESR: Equality -> Sort -> Range)
			// status: filtrado exacto
			// created_at: ordenamiento FIFO
			// lock_until: rango de elegibilidad
			Keys: bson.D{
				{Key: "status", Value: 1},
				{Key: "created_at", Value: 1},
				{Key: "lock_until", Value: 1},
			},
			Options: options.Index().SetName("idx_fifo_status_created_lock"),
		},
		{
			Keys:    bson.D{{Key: "type", Value: 1}},
			Options: options.Index().SetName("idx_type"),
		},
	}

	_, err := q.mainColl.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("error creando índices de la cola: %w", err)
	}

	q.config.Logger.Info("Índices de la cola asegurados correctamente")
	return nil
}

// PendingCount devuelve cuántos trabajos están actualmente en espera.
// Útil para healthchecks y métricas.
func (q *Queue) PendingCount(ctx context.Context) (int64, error) {
	return q.mainColl.CountDocuments(ctx, bson.M{"status": StatusPending})
}

// =============================================================================
// OPERACIONES PÚBLICAS
// =============================================================================

// Enqueue añade un nuevo trabajo a la cola.
func (q *Queue) Enqueue(ctx context.Context, jobType string, payload bson.M) error {
	job := Job{
		ID:        primitive.NewObjectID(),
		Type:      jobType,
		Payload:   payload,
		Status:    StatusPending,
		CreatedAt: time.Now(),
		LockUntil: time.Now(), // Disponible inmediatamente
		Retries:   0,
	}

	_, err := q.mainColl.InsertOne(ctx, job)
	if err != nil {
		return fmt.Errorf("error encolando trabajo: %w", err)
	}
	q.config.Logger.WithFields(map[string]interface{}{
		"job_id": job.ID.Hex(),
		"type":   jobType,
	}).Debug("Trabajo encolado")
	return nil
}

// Start lanza los workers en segundo plano. NO es bloqueante.
func (q *Queue) Start() {
	q.config.Logger.WithFields(map[string]interface{}{
		"workers": q.config.WorkerCount,
	}).Info("Iniciando workers de la cola")

	for i := 0; i < q.config.WorkerCount; i++ {
		q.wg.Add(1)
		go q.workerLoop(i)
	}
}

// Stop detiene la cola de forma segura (Graceful Shutdown).
// Cancela el contexto de los workers y espera a que terminen sus iteraciones actuales.
func (q *Queue) Stop() {
	q.config.Logger.Info("Deteniendo cola, esperando a que los workers terminen...")
	q.cancel()

	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		q.config.Logger.Info("Todos los workers se detuvieron limpiamente")
	case <-time.After(30 * time.Second):
		q.config.Logger.Warn("Timeout esperando workers, forzando cierre")
	}
}

// =============================================================================
// LÓGICA INTERNA (WORKERS)
// =============================================================================

func (q *Queue) workerLoop(workerID int) {
	defer q.wg.Done()
	q.config.Logger.WithFields(map[string]interface{}{
		"worker_id": workerID,
	}).Info("Worker iniciado")

	for {
		select {
		case <-q.ctx.Done():
			q.config.Logger.WithFields(map[string]interface{}{
				"worker_id": workerID,
			}).Info("Worker detenido por señal")
			return
		default:
			job, err := q.claimJob(q.ctx)
			if err != nil {
				if errors.Is(err, mongo.ErrNoDocuments) {
					time.Sleep(q.config.PollInterval)
					continue
				}
				q.config.Logger.WithFields(map[string]interface{}{
					"worker_id": workerID,
					"error":     err,
				}).Error("Error reclamando trabajo")
				time.Sleep(q.config.PollInterval)
				continue
			}
			q.processJob(workerID, job)
		}
	}
}

// claimJob obtiene el trabajo PENDIENTE MÁS ANTIGUO de forma atómica.
// Si otro worker lo tomó primero, o está bloqueado, retorna mongo.ErrNoDocuments.
func (q *Queue) claimJob(ctx context.Context) (*Job, error) {
	now := time.Now()
	filter := bson.M{
		"status":     StatusPending,
		"lock_until": bson.M{"$lte": now}, // Solo trabajos desbloqueados
	}

	update := bson.M{
		"$set": bson.M{
			"status":     StatusProcessing,
			"lock_until": now.Add(q.config.LockDuration),
			"started_at": now,
		},
	}

	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetSort(bson.D{{Key: "created_at", Value: 1}}) // FIFO Estricto

	var job Job
	err := q.mainColl.FindOneAndUpdate(ctx, filter, update, opts).Decode(&job)
	if err != nil {
		return nil, err
	}

	return &job, nil
}

// processJob ejecuta la lógica de negocio y maneja el resultado.
func (q *Queue) processJob(workerID int, job *Job) {
	q.config.Logger.WithFields(map[string]interface{}{
		"worker_id": workerID,
		"job_id":    job.ID.Hex(),
		"type":      job.Type,
	}).Info("Procesando trabajo")

	// Timeout de procesamiento = LockDuration - margen de seguridad
	procTimeout := q.config.LockDuration - 2*time.Second
	if procTimeout < 1*time.Second {
		procTimeout = 1 * time.Second
	}
	procCtx, cancel := context.WithTimeout(q.ctx, procTimeout)
	defer cancel()

	err := q.processor(procCtx, job)

	if err != nil {
		q.handleFailure(job, err)
	} else {
		q.handleSuccess(job)
	}
}

func (q *Queue) handleSuccess(job *Job) {
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"status":      StatusCompleted,
			"finished_at": now,
			"lock_until":  now,
		},
	}
	_, err := q.mainColl.UpdateOne(q.ctx, bson.M{"_id": job.ID}, update)
	if err != nil {
		q.config.Logger.WithFields(map[string]interface{}{
			"job_id": job.ID.Hex(),
			"error":  err,
		}).Error("Error actualizando trabajo a completado")
	} else {
		q.config.Logger.WithFields(map[string]interface{}{
			"job_id": job.ID.Hex(),
		}).Info("Trabajo completado")
	}
}

func (q *Queue) handleFailure(job *Job, procErr error) {
	job.Retries++
	job.ErrorMessage = procErr.Error()
	now := time.Now()

	var targetStatus string
	var nextLock time.Time

	if job.Retries >= q.config.MaxRetries {
		targetStatus = StatusDeadLetter
		nextLock = now
		q.config.Logger.WithFields(map[string]interface{}{
			"job_id":  job.ID.Hex(),
			"retries": job.Retries,
		}).Warn("Trabajo alcanzó límite de reintentos, moviendo a DLQ")
	} else {
		targetStatus = StatusPending
		// Backoff exponencial: 2^retries minutos (máx 60m para evitar locks eternos)
		backoff := int(math.Pow(2, float64(job.Retries)))
		if backoff > 60 {
			backoff = 60
		}
		nextLock = now.Add(time.Duration(backoff) * q.config.BackoffUnit)
		q.config.Logger.WithFields(map[string]interface{}{
			"job_id":  job.ID.Hex(),
			"retries": job.Retries,
			"backoff": backoff,
		}).Warn("Trabajo falló, reencolando con backoff")
	}

	update := bson.M{
		"$set": bson.M{
			"status":        targetStatus,
			"retries":       job.Retries,
			"error_message": job.ErrorMessage,
			"lock_until":    nextLock,
			"finished_at":   now,
		},
	}

	_, dbErr := q.mainColl.UpdateOne(q.ctx, bson.M{"_id": job.ID}, update)
	if dbErr != nil {
		q.config.Logger.WithFields(map[string]interface{}{
			"job_id": job.ID.Hex(),
			"error":  dbErr,
		}).Error("Error actualizando estado de trabajo fallido")
		return
	}

	// Si es DLQ y tenemos colección dedicada, mover físicamente el documento.
	// Nota: Esta operación no es transaccional. Para la mayoría de colas,
	// la consistencia eventual en DLQ es aceptable.
	if targetStatus == StatusDeadLetter && q.dlqColl != nil {
		job.Status = StatusDeadLetter
		_, moveErr := q.dlqColl.InsertOne(q.ctx, job)
		if moveErr != nil {
			q.config.Logger.WithFields(map[string]interface{}{
				"job_id": job.ID.Hex(),
				"error":  moveErr,
			}).Error("Error insertando en DLQ física")
		} else {
			_, delErr := q.mainColl.DeleteOne(q.ctx, bson.M{"_id": job.ID})
			if delErr != nil {
				q.config.Logger.WithFields(map[string]interface{}{
					"job_id": job.ID.Hex(),
					"error":  delErr,
				}).Warn("Trabajo movido a DLQ pero no se borró de la principal")
			}
		}
	}
}
