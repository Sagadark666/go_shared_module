package webserver

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
)

// HandlerFunc tipo para manejadores HTTP
type HandlerFunc func(ctx *Context)

// Server representa el servidor HTTP
type Server struct {
	config        *Config
	logger        *logging.Logger
	router        *Router
	httpServer    *http.Server
	shutdownHooks []func()
}

// New crea una nueva instancia del servidor
func New(config *Config) *Server {
	if config.Logger == nil {
		config.Logger = logging.DefaultLogger
	}

	router := NewRouter()

	return &Server{
		config: config,
		logger: config.Logger.WithFields(map[string]interface{}{"module": "webserver"}),
		router: router,
	}
}

// Start inicia el servidor HTTP
func (s *Server) Start() {
	s.httpServer = &http.Server{
		Addr:         ":" + s.config.Port,
		Handler:      s.router,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	// Registrar middlewares globales
	if s.config.LogRequests {
		s.router.Use(s.loggingMiddleware())
	}
	if s.config.EnableCORS {
		s.router.Use(s.corsMiddleware())
	}

	// Iniciar servidor en goroutine
	go func() {
		s.logger.WithFields(map[string]interface{}{
			"puerto": s.config.Port,
		}).Info("Iniciando servidor HTTP")
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Fatal("Error al iniciar el servidor: %v", err)
		}
	}()

	// Esperar señales de terminación
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	s.logger.Info("Apagando servidor...")

	// Ejecutar hooks de apagado
	for _, hook := range s.shutdownHooks {
		hook()
	}

	// Apagar servidor con timeout
	ctx, cancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("Error al apagar el servidor: %v", err)
	}
	s.logger.Info("Servidor detenido correctamente")
}

// AddShutdownHook añade una función a ejecutar al apagar el servidor
func (s *Server) AddShutdownHook(fn func()) {
	s.shutdownHooks = append(s.shutdownHooks, fn)
}

// Router devuelve el enrutador del servidor
func (s *Server) Router() *Router {
	return s.router
}
