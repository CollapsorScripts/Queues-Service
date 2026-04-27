package server

import (
	"net/http"
	"strconv"
	"time"
)

// handle - обрабатывает HTTP-запросы на маршрутах /{queue}
func (r *Router) handle(w http.ResponseWriter, req *http.Request) {
	queue := req.PathValue("queue")
	if queue == "" {
		http.NotFound(w, req)
		return
	}

	switch req.Method {
	case http.MethodPut:
		{
			log.Debugf("Пришел put-запрос: %s", queue)
			r.put(queue, w, req)
		}

	case http.MethodGet:
		{
			log.Debugf("Пришел get-запрос: %s", queue)
			r.get(queue, w, req)
		}

	default:
		{
			log.Debugf("Неподдерживаемый метод: %s", req.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

// put - обрабатывает HTTP-запросы на маршрутах /{queue} для метода PUT
func (r *Router) put(queue string, w http.ResponseWriter, req *http.Request) {
	v := req.URL.Query().Get("v")
	if v == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Debugf("Параметр PUT-запроса: %s", v)

	if !r.broker.Put(queue, v) {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// get - обрабатывает HTTP-запросы на маршрутах /{queue} для метода GET
func (r *Router) get(queue string, w http.ResponseWriter, req *http.Request) {
	timeoutStr := req.URL.Query().Get("timeout")

	var timeout time.Duration

	if timeoutStr != "" {
		sec, err := strconv.Atoi(timeoutStr)
		if err != nil || sec <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		timeout = time.Duration(sec) * time.Second
	}

	msg, ok := r.broker.Get(queue, timeout)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	log.Debugf("GET-запрос на извлечение: %s?v=%s", queue, msg)

	w.Write([]byte(msg))
}
