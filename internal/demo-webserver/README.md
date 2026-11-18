# Demo: pkg/webserver

Este demo muestra cómo usar el paquete `pkg/webserver` desde el caso más simple hasta patrones más estructurados.

## Cómo ejecutar

```sh
cd go_shared_module
GO111MODULE=on go run ./internal/demo-webserver/main.go
```

## Casos de uso incluidos

1. **Hello World**: Ruta simple con texto plano (`/`)
2. **Respuesta JSON**: Ruta que responde con JSON (`/json`)
3. **Parámetros y manejo de error**: Ruta que valida parámetros (`/hello?nombre=Juan`)
4. **Middleware global**: Logging de todas las peticiones
5. **Grupos de rutas**: Prefijo `/api`, middleware de grupo, rutas `/api/time` y `/api/echo`
6. **Redirección**: Ruta que redirige (`/redirect`)
7. **Archivo estático**: Sirve un archivo local (`/file`)

## Ejemplo de uso

- Accede a `http://localhost:8080/` para ver el hello world
- Prueba `http://localhost:8080/json` para ver JSON
- Prueba `http://localhost:8080/hello?nombre=Juan`
- Prueba `http://localhost:8080/api/time` y `http://localhost:8080/api/echo?msg=hola`
- Prueba `http://localhost:8080/redirect`
- Prueba `http://localhost:8080/file` (si existe `README.md`)

---

Consulta el código en `main.go` para ver cómo se implementa cada patrón.
