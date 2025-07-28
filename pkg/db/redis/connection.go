package redis

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

var (
	Client *redis.Client
	ctx    = context.Background()
)

// Init inicializa la conexión a Redis usando variables de entorno.
func Init() error {
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	Client = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDRESS"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       redisDB,
	})

	_, err := Client.Ping(ctx).Result()
	if err != nil {
		log.Printf("Failed to connect to Redis: %v", err)
		return err
	}
	log.Println("Connected to Redis successfully")
	return nil
}

// Close cierra la conexión a Redis.
// Close maneja el cierre seguro de la conexión
func Close() {
	if Client != nil {
		if err := Client.Close(); err != nil {
			log.Printf("⚠️ Error closing Redis: %v", err)
		}
	}
}
