package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"sync/atomic"

	"log/slog"

	"internetstatus/internal/config"
	"internetstatus/internal/handlers"
	"internetstatus/internal/health"
	"internetstatus/internal/metrics"
	"internetstatus/internal/middleware"
	"internetstatus/internal/websocket"
)

type Server struct {
	cfg        config.Config
	httpServer *http.Server
	listener   net.Listener
	manager    *websocket.Manager
	logger     *slog.Logger
	metrics    *metrics.Metrics
	served     atomic.Bool
}

type Options struct {
	Config  config.Config
	Logger  *slog.Logger
	Metrics *metrics.Metrics
	Manager *websocket.Manager
}

func New(opts Options) (*Server, error) {
	apiHandlers := handlers.New(opts.Config)
	healthSvc := health.New(opts.Config, opts.Manager)
	wsHandler := websocket.NewHandler(opts.Manager, opts.Metrics, opts.Config.PingInterval)

	mux := http.NewServeMux()
	mux.HandleFunc("/", apiHandlers.Root)
	mux.HandleFunc("/version", apiHandlers.Version)
	mux.HandleFunc("/v1/ping", apiHandlers.Ping)
	mux.HandleFunc("/health/live", healthSvc.Live)
	mux.HandleFunc("/health/ready", healthSvc.Ready)
	if opts.Config.EnableMetrics {
		mux.Handle("/metrics", opts.Metrics.Handler())
	}
	if opts.Config.EnableWS {
		mux.Handle("/ws", wsHandler)
	}

	chain := middleware.Chain(
		mux,
		middleware.SecurityHeaders,
		middleware.RequestID,
		middleware.RequestSizeLimit(opts.Config.RequestSizeBytes),
		middleware.Logging(opts.Logger, opts.Metrics),
		middleware.Recovery(opts.Logger, opts.Metrics),
		middleware.RateLimit(middleware.NewRateLimiter(opts.Config.RateLimitRPS, opts.Config.RateLimitBurst), opts.Metrics),
	)

	httpServer := &http.Server{
		Addr:           ":" + opts.Config.Port,
		Handler:        chain,
		ReadTimeout:    opts.Config.ReadTimeout,
		WriteTimeout:   opts.Config.WriteTimeout,
		IdleTimeout:    opts.Config.IdleTimeout,
		MaxHeaderBytes: opts.Config.MaxHeaderBytes,
	}

	listener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil {
		return nil, err
	}

	wrapped := &limitedListener{
		Listener:       listener,
		maxConnections: int64(opts.Config.MaxConnections),
		metrics:        opts.Metrics,
	}

	return &Server{
		cfg:        opts.Config,
		httpServer: httpServer,
		listener:   wrapped,
		manager:    opts.Manager,
		logger:     opts.Logger,
		metrics:    opts.Metrics,
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- s.httpServer.Serve(s.listener)
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = s.httpServer.Shutdown(shutdownCtx)
	}()
	go func() {
		defer wg.Done()
		if s.manager != nil {
			_ = s.manager.Shutdown(shutdownCtx)
		}
	}()
	wg.Wait()

	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type limitedListener struct {
	net.Listener
	maxConnections int64
	metrics        *metrics.Metrics
	active         atomic.Int64
}

func (l *limitedListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		current := l.active.Load()
		if l.maxConnections > 0 && current >= l.maxConnections {
			if l.metrics != nil {
				l.metrics.IncDroppedConnections()
			}
			_ = conn.Close()
			continue
		}
		l.active.Add(1)
		if l.metrics != nil {
			l.metrics.SetActiveConnections(l.active.Load())
		}
		return &trackedConn{Conn: conn, release: func() {
			l.active.Add(-1)
			if l.metrics != nil {
				l.metrics.SetActiveConnections(l.active.Load())
			}
		}}, nil
	}
}

type trackedConn struct {
	net.Conn
	release func()
	once    sync.Once
}

func (c *trackedConn) Close() error {
	c.once.Do(func() {
		if c.release != nil {
			c.release()
		}
	})
	return c.Conn.Close()
}
