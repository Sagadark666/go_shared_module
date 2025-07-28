package webserver

import (
	"context"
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
