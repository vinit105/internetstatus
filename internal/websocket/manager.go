package websocket

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"internetstatus/internal/config"
	"internetstatus/internal/metrics"
)

var ErrCapacityReached = errors.New("websocket capacity reached")

type Manager struct {
	mu      sync.Mutex
	conns   map[*websocket.Conn]struct{}
	max     int64
	metrics *metrics.Metrics
}

func New(cfg config.Config, metrics *metrics.Metrics) *Manager {
	return &Manager{
		conns:   make(map[*websocket.Conn]struct{}),
		max:     int64(cfg.MaxConnections),
		metrics: metrics,
	}
}

func (m *Manager) ActiveConnections() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.conns))
}

func (m *Manager) TryAdd(conn *websocket.Conn) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.max > 0 && int64(len(m.conns)) >= m.max {
		return ErrCapacityReached
	}
	m.conns[conn] = struct{}{}
	m.metrics.SetWebsocketConnections(int64(len(m.conns)))
	return nil
}

func (m *Manager) Remove(conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.conns, conn)
	m.metrics.SetWebsocketConnections(int64(len(m.conns)))
}

func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(m.conns))
	for conn := range m.conns {
		conns = append(conns, conn)
	}
	m.mu.Unlock()

	var wg sync.WaitGroup
	for _, conn := range conns {
		wg.Add(1)
		go func(c *websocket.Conn) {
			defer wg.Done()
			_ = c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"), time.Now().Add(5*time.Second))
			_ = c.Close()
		}(conn)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

var websocketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
