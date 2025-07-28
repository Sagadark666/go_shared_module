package tools

import (
	"reflect"
	"runtime"
	"strings"
)

// GetFunctionName obtiene el nombre de una función
func GetFunctionName(f interface{}) string {
	// Obtener el nombre completo de la función
	fullName := runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name()

	// Extraer solo el nombre de la función (sin el paquete)
	parts := strings.Split(fullName, ".")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return fullName
}
