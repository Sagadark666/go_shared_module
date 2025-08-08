package webserver

import (
	"context"
	"encoding/json"
	"net/http"
)

// Context encapsula la petición y respuesta HTTP
type Context struct {
	Request  *http.Request
	Response http.ResponseWriter
	values   map[interface{}]interface{}
}

// NewContext crea un nuevo contexto
func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Request:  r,
		Response: w,
		values:   make(map[interface{}]interface{}),
	}
}

// Set establece un valor en el contexto
func (c *Context) Set(key, value interface{}) {
	c.values[key] = value
}

// Get obtiene un valor del contexto
func (c *Context) Get(key interface{}) (interface{}, bool) {
	val, ok := c.values[key]
	return val, ok
}

// Context devuelve el contexto de la petición
func (c *Context) Context() context.Context {
	return c.Request.Context()
}

// WithContext devuelve una nueva instancia con el contexto actualizado
func (c *Context) WithContext(ctx context.Context) *Context {
	newCtx := *c
	newCtx.Request = c.Request.WithContext(ctx)
	return &newCtx
}

// ✅ Método para parsear JSON del request
func (c *Context) ShouldBindJSON(obj interface{}) error {
	return json.NewDecoder(c.Request.Body).Decode(obj)
}

// ✅ Método para obtener parámetros de la URL
func (c *Context) Param(key string) string {
	// Esto dependería de cómo el router maneja los parámetros
	// Por ahora, simple implementación
	if val, ok := c.Get("param_" + key); ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// ✅ Método para obtener query parameters
func (c *Context) Query(key string) string {
	return c.Request.URL.Query().Get(key)
}
