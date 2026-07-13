package health

import (
	"encoding/json"
	"net/http"
	"runtime"

	"internetstatus/internal/config"
	"internetstatus/internal/websocket"
)

type Service struct {
	cfg     config.Config
	manager *websocket.Manager
}

func New(cfg config.Config, manager *websocket.Manager) *Service {
	return &Service{cfg: cfg, manager: manager}
}

func (s *Service) Live(w http.ResponseWriter, r *http.Request) {
	s.writeStatus(w, http.StatusOK, "live")
}

func (s *Service) Ready(w http.ResponseWriter, r *http.Request) {
	if s.cfg.EnableWS && s.manager == nil {
		s.writeStatus(w, http.StatusServiceUnavailable, "not_ready")
		return
	}
	s.writeStatus(w, http.StatusOK, "ready")
}

func (s *Service) writeStatus(w http.ResponseWriter, status int, state string) {
	connections := int64(0)
	if s.manager != nil {
		connections = s.manager.ActiveConnections()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":      state,
		"region":      s.cfg.Region,
		"goroutines":  runtime.NumGoroutine(),
		"connections": connections,
		"memory_alloc": memoryAllocBytes(),
	})
}

func memoryAllocBytes() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.Alloc
}
