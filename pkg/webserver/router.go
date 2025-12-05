package webserver

import (
	"net/http"
	"strings"

	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/tools"
)

// Router maneja el enrutamiento HTTP
type Router struct {
	mux         *http.ServeMux
	middlewares []MiddlewareFunc
	routes      []RouteInfo
}

// NewRouter crea un nuevo enrutador
func NewRouter() *Router {
	return &Router{
		mux: http.NewServeMux(),
	}
}

// RouteInfo información sobre rutas registradas
type RouteInfo struct {
	Method  string
	Path    string
	Handler string
}

// MiddlewareFunc tipo para funciones middleware
type MiddlewareFunc func(next http.Handler) http.Handler

// Use añade un middleware global
func (r *Router) Use(middleware MiddlewareFunc) {
	r.middlewares = append(r.middlewares, middleware)
}

// Handle registra una ruta con su handler
func (r *Router) Handle(method, path string, handler HandlerFunc) {
	wrappedHandler := r.wrapHandler(handler)
	fullPath := method + " " + path

	r.mux.HandleFunc(fullPath, func(w http.ResponseWriter, req *http.Request) {
		// Verificar método HTTP
		if req.Method != method {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		wrappedHandler(w, req)
	})

	// Registrar para documentación/información
	handlerName := tools.GetFunctionName(handler)

	// Registrar para documentación/información
	r.routes = append(r.routes, RouteInfo{
		Method:  method,
		Path:    path,
		Handler: handlerName,
	})
}

// ServeHTTP implementa http.Handler
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	handler := r.applyMiddlewares(r.mux)
	handler.ServeHTTP(w, req)
}

// wrapHandler envuelve nuestro HandlerFunc en un http.HandlerFunc
func (r *Router) wrapHandler(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := NewContext(w, req)
		h(ctx)
	}
}

// applyMiddlewares aplica los middlewares al handler
func (r *Router) applyMiddlewares(handler http.Handler) http.Handler {
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		handler = r.middlewares[i](handler)
	}
	return handler
}

// Group crea un grupo de rutas con un prefijo común
func (r *Router) Group(prefix string, fn func(*RouteGroup)) {
	group := &RouteGroup{
		router: r,
		prefix: strings.TrimSuffix(prefix, "/"),
	}
	fn(group)
}

// CountRoutes retorna el número total de rutas registradas
func (r *Router) CountRoutes() int {
	return len(r.routes)
}

func (r *Router) GetRoutes() []RouteInfo {
	return r.routes
}

// RouteGroup representa un grupo de rutas
type RouteGroup struct {
	router     *Router
	prefix     string
	middleware []MiddlewareFunc
}

// Use añade middleware al grupo
func (g *RouteGroup) Use(middleware MiddlewareFunc) {
	g.middleware = append(g.middleware, middleware)
}

// Handle registra una ruta en el grupo
func (g *RouteGroup) Handle(method, path string, handler HandlerFunc) {
	fullPath := g.prefix + path

	// Crear handler con middleware de grupo
	wrappedHandler := func(ctx *Context) {
		// Aplicar middlewares de grupo
		handlerWithMiddleware := g.applyGroupMiddlewares(handler)
		handlerWithMiddleware(ctx)
	}

	g.router.Handle(method, fullPath, wrappedHandler)
}

// Group crea un subgrupo dentro del grupo actual
func (g *RouteGroup) Group(prefix string, fn func(*RouteGroup)) {
	subGroup := &RouteGroup{
		router:     g.router,
		prefix:     g.prefix + strings.TrimSuffix(prefix, "/"),
		middleware: append([]MiddlewareFunc{}, g.middleware...), // Copia los middlewares del grupo padre
	}
	fn(subGroup)
}

// applyGroupMiddlewares aplica los middlewares del grupo
func (g *RouteGroup) applyGroupMiddlewares(h HandlerFunc) HandlerFunc {
	for i := len(g.middleware) - 1; i >= 0; i-- {
		// Convertir MiddlewareFunc a middleware para nuestro contexto
		mw := func(next HandlerFunc) HandlerFunc {
			return func(ctx *Context) {
				// Convertir HandlerFunc a http.HandlerFunc
				nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					next(ctx)
				})

				// Aplicar middleware
				wrapped := g.middleware[i](nextHandler)

				// Ejecutar el middleware
				wrapped.ServeHTTP(ctx.Response, ctx.Request)
			}
		}

		h = mw(h)
	}
	return h
}
