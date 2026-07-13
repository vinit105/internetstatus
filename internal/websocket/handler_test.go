package websocket

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"internetstatus/internal/config"
	"internetstatus/internal/metrics"
)

func TestWebsocketEchoPingPong(t *testing.T) {
	metricSet := metrics.New()
	manager := New(config.Config{MaxConnections: 8, PingInterval: time.Second}, metricSet)
	handler := NewHandler(manager, metricSet, time.Second)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + server.URL[len("http"):]
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteMessage(websocket.TextMessage, []byte("PING")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(payload) != "PONG" {
		t.Fatalf("expected PONG, got %q", payload)
	}
}
