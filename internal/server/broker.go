package server

import (
	"sync"
	"time"
)

// waiter - структура, представляющая ожидающего потребителя
type waiter struct {
	ch   chan string
	dead bool
}

// queue - структура, представляющая очередь сообщений
type queue struct {
	msgs    []string
	waiters []*waiter
}

// Broker - структура, представляющая брокера
type Broker struct {
	mu     sync.Mutex
	queues map[string]*queue
	closed bool
}

// NewBroker - создаёт новый брокер
func NewBroker() *Broker {
	return &Broker{
		queues: make(map[string]*queue),
	}
}

// getQueue - возвращает очередь по имени, создавая её, если она не существует
func (b *Broker) getQueue(name string) *queue {
	q := b.queues[name]
	if q == nil {
		q = &queue{}
		b.queues[name] = q
	}
	return q
}

// cleanWaiters - удаляет мёртвых ожидающих из очереди
func (b *Broker) cleanWaiters(q *queue) {
	n := 0
	for _, w := range q.waiters {
		if !w.dead {
			q.waiters[n] = w
			n++
		}
	}
	q.waiters = q.waiters[:n]
}

// Put - помещает сообщение в очередь
func (b *Broker) Put(name, msg string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return false
	}

	q := b.getQueue(name)
	b.cleanWaiters(q)

	// первым отдаём ожидающему consumer
	if len(q.waiters) > 0 {
		w := q.waiters[0]
		q.waiters = q.waiters[1:]
		w.dead = true
		w.ch <- msg
		return true
	}

	// иначе кладём в очередь
	q.msgs = append(q.msgs, msg)

	return true
}

// Get - получает сообщение из очереди
func (b *Broker) Get(name string, timeout time.Duration) (string, bool) {
	b.mu.Lock()

	if b.closed {
		b.mu.Unlock()
		return "", false
	}

	q := b.getQueue(name)

	// есть готовое сообщение
	if len(q.msgs) > 0 {
		msg := q.msgs[0]
		q.msgs = q.msgs[1:]
		b.mu.Unlock()

		return msg, true
	}

	// timeout не указан
	if timeout <= 0 {
		b.mu.Unlock()
		return "", false
	}

	// регистрируем ожидание
	w := &waiter{
		ch: make(chan string, 1),
	}

	q.waiters = append(q.waiters, w)

	b.mu.Unlock()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case msg, ok := <-w.ch:
		if !ok {
			return "", false
		}
		return msg, true

	case <-timer.C:
		b.mu.Lock()
		w.dead = true
		b.mu.Unlock()

		return "", false
	}
}

// Close - закрывает брокер, отменяя все ожидания
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}

	b.closed = true

	for _, q := range b.queues {
		for _, w := range q.waiters {
			if !w.dead {
				close(w.ch)
				w.dead = true
			}
		}
		q.waiters = nil
	}
}
