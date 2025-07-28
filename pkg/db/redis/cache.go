package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Set guarda cualquier valor con expiración automática
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// Get obtiene un valor como string
func Get(ctx context.Context, key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// SetJSON guarda cualquier estructura como JSON
func SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}
	return Set(ctx, key, jsonData, expiration)
}

// GetJSON obtiene y decodifica JSON a una estructura
func GetJSON(ctx context.Context, key string, dest interface{}) error {
	jsonData, err := Get(ctx, key)
	if err != nil {
		return fmt.Errorf("error getting key: %w", err)
	}
	return json.Unmarshal([]byte(jsonData), dest)
}

// Delete elimina una o más claves
func Delete(ctx context.Context, keys ...string) error {
	return Client.Del(ctx, keys...).Err()
}

// GetValidationCache - Operación específica para tu caso de uso
func GetValidationCache(ctx context.Context, service string, jobID int, dest interface{}) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return GetJSON(ctx, key, dest)
}

// SetValidationCache - Operación específica para tu caso de uso
func SetValidationCache(ctx context.Context, service string, jobID int, value interface{}, expiration time.Duration) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return SetJSON(ctx, key, value, expiration)
}

// DeleteValidationCache - Operación específica para tu caso de uso
func DeleteValidationCache(ctx context.Context, service string, jobID int) error {
	key := fmt.Sprintf("%s_cache_id_%d", service, jobID)
	return Delete(ctx, key)
}
