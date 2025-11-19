package grpc_gateway

import (
	"context"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"
	"golang.org/x/net/http2"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
)

type Server struct {
	Server *http.Server
	cfg    *config.Config
}

func NewServer(cfg *config.Config, handler http.Handler) (*Server, error) {
	const appCtx = "grpc_gateway.NewServer"
	httpServer := &http.Server{
		Addr:              net.JoinHostPort("", cfg.HttpServer.Port),
		Handler:           handler,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	http2Server := &http2.Server{
		IdleTimeout:      30 * time.Second,
		ReadIdleTimeout:  15 * time.Second,
		PingTimeout:      10 * time.Second,
		WriteByteTimeout: 10 * time.Second,
	}

	if err := http2.ConfigureServer(httpServer, http2Server); err != nil {
		zap.L().Fatal(appCtx+": ошибка настройки HTTP/2", zap.Error(err))
	}

	return &Server{
		Server: httpServer,
		cfg:    cfg,
	}, nil
}

func (s *Server) GetListener() net.Listener {
	const appCtx = "grpc_gateway.Server.GetListener"
	l, err := net.Listen("tcp", net.JoinHostPort(s.cfg.HttpServer.Host, s.cfg.HttpServer.Port))
	if err != nil {
		zap.L().Fatal(appCtx+": ошибка создания слушателя", zap.Error(err))
	}

	return l
}

func (s *Server) Serve(lis net.Listener) {
	const appCtx = "grpc_gateway.Server.Serve"
	zap.L().Info(appCtx+": HTTP сервер запущен", zap.String("addr", s.Server.Addr))

	if err := s.Server.Serve(lis); err != nil {
		zap.L().Error(appCtx+": ошибка запуска HTTP сервера", zap.Error(err))
	}
}

func (s *Server) Shutdown() {
	const appCtx = "grpc_gateway.Server.Shutdown"
	zap.L().Info(appCtx + ": остановка HTTP сервера")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Server.Shutdown(ctx); err != nil {
		zap.L().Error(appCtx+": ошибка при завершении сервера", zap.Error(err))
		return
	}

	zap.L().Info(appCtx + ": сервер успешно остановлен")
}
