package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
)

// Router - структура, представляющая HTTP-роутер
type Router struct {
	mux    *http.ServeMux
	server *http.Server
	host   string
	broker *Broker
}

// New - создает новый экземпляр Router
func New(addr string, port int) *Router {
	mux := http.NewServeMux()

	hostAddr := net.JoinHostPort(addr, fmt.Sprintf("%d", port))
	log.Infof("Адрес хоста: %s", hostAddr)
	broker := NewBroker()

	router := &Router{
		mux:    mux,
		host:   hostAddr,
		broker: broker,
		server: &http.Server{
			Addr:    hostAddr,
			Handler: mux,
		},
	}

	log.Debugf("Роутер: %+v", router)

	// Регистрируем маршруты
	router.registerRoutes()

	return router
}

// registerRoutes - регистрирует маршруты для обработки HTTP-запросов
func (r *Router) registerRoutes() {
	r.mux.HandleFunc("/{queue}", r.handle)
}

// Run - запускает HTTP-сервер на указанном адресе и порту в Router
func (r *Router) Run() error {
	return r.server.ListenAndServe()
}

// Shutdown - останавливает HTTP-сервер
func (r *Router) Shutdown(ctx context.Context) error {
	return r.server.Shutdown(ctx)
}
