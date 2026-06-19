package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MultiWriter escribe en múltiples destinos
type MultiWriter struct {
	writers []io.Writer
}

func (mw *MultiWriter) Write(p []byte) (n int, err error) {
	for _, w := range mw.writers {
		n, err = w.Write(p)
		if err != nil {
			return n, err
		}
	}
	return len(p), nil
}

func NewMultiWriter(writers ...io.Writer) io.Writer {
	return &MultiWriter{writers: writers}
}

// FileWriter escribe en archivos con rotación
type FileWriter struct {
	mu        sync.Mutex
	directory string
	filename  string
	file      *os.File
	current   string
}

func NewFileWriter(directory, filename string) (*FileWriter, error) {
	if err := os.MkdirAll(directory, 0755); err != nil {
		return nil, err
	}
	
	w := &FileWriter{
		directory: directory,
		filename:  filename,
	}
	
	if err := w.rotate(); err != nil {
		return nil, err
	}
	
	return w, nil
}

func (w *FileWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	// Rotar si es un nuevo día
	current := time.Now().Format("2006-01-02")
	if current != w.current {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	
	return w.file.Write(p)
}

func (w *FileWriter) rotate() error {
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			return err
		}
	}
	
	date := time.Now().Format("2006-01-02")
	w.current = date
	
	filename := fmt.Sprintf("%s-%s.log", w.filename, date)
	path := filepath.Join(w.directory, filename)
	
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	
	w.file = file
	return nil
}

func (w *FileWriter) Close() error {
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}