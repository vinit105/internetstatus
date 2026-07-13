package app

import (
	"context"
	"log/slog"

	"internetstatus/internal/config"
	"internetstatus/internal/metrics"
	"internetstatus/internal/server"
	"internetstatus/internal/websocket"
)

type App struct {
	server  *server.Server
	logger  *slog.Logger
	metrics *metrics.Metrics
}

func New(cfg config.Config, logger *slog.Logger) (*App, error) {
	metricSet := metrics.New()
	manager := websocket.New(cfg, metricSet)
	serv, err := server.New(server.Options{Config: cfg, Logger: logger, Metrics: metricSet, Manager: manager})
	if err != nil {
		return nil, err
	}
	return &App{server: serv, logger: logger, metrics: metricSet}, nil
}

func (a *App) Run(ctx context.Context) error {
	a.logger.Info("starting server")
	defer a.logger.Info("server stopped")
	return a.server.Run(ctx)
}
