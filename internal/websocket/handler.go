package websocket

import (
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"internetstatus/internal/metrics"
)

type Handler struct {
	manager      *Manager
	metrics      *metrics.Metrics
	pingInterval time.Duration
}

func NewHandler(manager *Manager, metrics *metrics.Metrics, pingInterval time.Duration) *Handler {
	return &Handler{manager: manager, metrics: metrics, pingInterval: pingInterval}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	if err := h.manager.TryAdd(conn); err != nil {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "capacity reached"), time.Now().Add(time.Second))
		_ = conn.Close()
		return
	}
	defer h.manager.Remove(conn)
	defer func() { _ = conn.Close() }()

	_ = conn.SetReadDeadline(time.Now().Add(h.pingInterval * 2))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(h.pingInterval * 2))
	})

	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if messageType != websocket.TextMessage && messageType != websocket.BinaryMessage {
			continue
		}
		if strings.TrimSpace(string(payload)) != "PING" {
			continue
		}
		h.metrics.IncWebsocketMessage()
		if err := conn.WriteMessage(websocket.TextMessage, []byte("PONG")); err != nil {
			return
		}
	}
}
