package mssql

import (
	"context"
	"os"
	"testing"
)

func TestDBManager_ConnectAndTx(t *testing.T) {
	// Usa variables de entorno o configura aquí los valores de prueba
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_DATABASE", "testdb")
	os.Setenv("DB_USER", "sa")
	os.Setenv("DB_PASSWORD", "yourStrong(!)Password")

	manager := NewDBManager()
	manager.AddConfig("default", GetConfigFromEnv())

	// Probar conexión
	err := manager.Connect(context.Background(), "default")
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer manager.Close()

	// Probar transacción vacía (solo abre y cierra)
	// err = manager.WithTx(context.Background(), "default", func(tx interface{}) error {
	// 	// Aquí podrías hacer operaciones reales con tx (*sql.Tx)
	// 	return nil
	// })
	// if err != nil {
	// 	t.Fatalf("WithTx failed: %v", err)
	// }
}
