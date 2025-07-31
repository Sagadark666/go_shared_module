package httpclient

import (
	"encoding/json"
	"io"
)

// ParseJSON decodifica el cuerpo de la respuesta en la estructura destino
func (r *Response) ParseJSON(dest interface{}) error {
	return json.Unmarshal(r.Body, dest)
}

// GetHeader obtiene el valor de un encabezado
func (r *Response) GetHeader(key string) string {
	return r.Headers.Get(key)
}

// IsSuccess verifica si la respuesta fue exitosa (código 2xx)
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// WriteBody escribe el cuerpo de la respuesta a un escritor
func (r *Response) WriteBody(w io.Writer) error {
	_, err := w.Write(r.Body)
	return err
}
