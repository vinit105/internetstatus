package handlers

import (
	"encoding/json"
	"net/http"

	"internetstatus/internal/config"
)

type Handlers struct {
	cfg config.Config
}

func New(cfg config.Config) *Handlers {
	return &Handlers{cfg: cfg}
}

func (h *Handlers) Root(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("InternetStatus API\n"))
}

func (h *Handlers) Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Version(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"version": h.cfg.Version})
}
