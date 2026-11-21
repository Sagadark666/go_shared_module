package webserver

import (
	"encoding/json"
	"net/http"
)

// JSON envía una respuesta JSON
func (c *Context) JSON(status int, data interface{}) {
	c.Response.Header().Set("Content-Type", "application/json")
	c.Response.WriteHeader(status)

	if data != nil {
		if err := json.NewEncoder(c.Response).Encode(data); err != nil {
			http.Error(c.Response, "Error encoding response", http.StatusInternalServerError)
		}
	}
}

// Text envía una respuesta de texto plano
func (c *Context) Text(status int, text string) {
	c.Response.Header().Set("Content-Type", "text/plain")
	c.Response.WriteHeader(status)
	c.Response.Write([]byte(text))
}

// Error envía una respuesta de error
func (c *Context) Error(status int, message string) {
	if status >= 500 {
		message = http.StatusText(status)
	}
	http.Error(c.Response, message, status)
}

// Redirect redirige a otra URL
func (c *Context) Redirect(status int, url string) {
	http.Redirect(c.Response, c.Request, url, status)
}

// NoContent envía una respuesta sin contenido
func (c *Context) NoContent(status int) {
	c.Response.WriteHeader(status)
}

// File envía un archivo
func (c *Context) File(filepath string) {
	http.ServeFile(c.Response, c.Request, filepath)
}
