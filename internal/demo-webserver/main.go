package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/webserver"
)

func main() {
	// 1. Caso más simple: Hello World
	fmt.Println("[demo-webserver] Iniciando servidor en :8080 ...")
	router := webserver.NewRouter()

	router.Handle("GET", "/", func(ctx *webserver.Context) {
		ctx.Text(http.StatusOK, "Hola mundo desde webserver!\n")
	})

	// 2. Respuesta JSON
	router.Handle("GET", "/json", func(ctx *webserver.Context) {
		ctx.JSON(http.StatusOK, map[string]interface{}{
			"message": "Respuesta JSON",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// 3. Manejo de parámetros y error
	router.Handle("GET", "/hello", func(ctx *webserver.Context) {
		nombre := ctx.Request.URL.Query().Get("nombre")
		if nombre == "" {
			ctx.Error(http.StatusBadRequest, "Falta el parámetro 'nombre'")
			return
		}
		ctx.Text(http.StatusOK, "Hola, "+nombre+"!\n")
	})

	// 4. Middleware global (logging)
	loggingMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(os.Stdout, "[LOG] %s %s\n", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	}
	router.Use(loggingMw)

	// 5. Grupo de rutas con prefijo y middleware
	router.Group("/api", func(api *webserver.RouteGroup) {
		api.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-API-Version", "1.0")
				next.ServeHTTP(w, r)
			})
		})

		api.Handle("GET", "/time", func(ctx *webserver.Context) {
			ctx.JSON(http.StatusOK, map[string]interface{}{"now": time.Now()})
		})
		api.Handle("GET", "/echo", func(ctx *webserver.Context) {
			msg := ctx.Request.URL.Query().Get("msg")
			ctx.JSON(http.StatusOK, map[string]string{"echo": msg})
		})
	})

	// 6. Redirección
	router.Handle("GET", "/redirect", func(ctx *webserver.Context) {
		ctx.Redirect(http.StatusFound, "/")
	})

	// 7. Archivo estático (si existe)
	router.Handle("GET", "/file", func(ctx *webserver.Context) {
		ctx.File("./README.md")
	})

	http.ListenAndServe(":8080", router)
}
