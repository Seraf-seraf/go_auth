package grpc_gateway

import (
	"context"
	"crypto/tls"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	tls2 "gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/pkg/tls"
	"golang.org/x/net/http2"
	"log"
	"net"
	"net/http"
	"time"
)

type Server struct {
	Server *http.Server
	cfg    *config.Config
}

func NewServer(cfg *config.Config, handler http.Handler) (*Server, error) {

	tlsConfig, err := tls2.NewConfig(
		cfg.HttpServer.PublicKeyPath,
		cfg.HttpServer.PrivateKeyPath,
		tls.NoClientCert,
		cfg.HttpServer.InsecureSkipVerify,
	)

	if err != nil {
		return nil, err
	}

	httpServer := &http.Server{
		Addr:              net.JoinHostPort("", cfg.HttpServer.Port),
		Handler:           handler,
		TLSConfig:         tlsConfig,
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

	if err = http2.ConfigureServer(httpServer, http2Server); err != nil {
		log.Fatalf("Ошибка настройки HTTP/2: %v", err)
	}

	return &Server{
		Server: httpServer,
		cfg:    cfg,
	}, nil
}

func (s *Server) GetListener() net.Listener {
	l, err := net.Listen("tcp", net.JoinHostPort(s.cfg.HttpServer.Host, s.cfg.HttpServer.Port))
	if err != nil {
		log.Fatalf("Ошибка создания HTTP слушателя: %v", err)
	}

	return l
}

func (s *Server) Serve(lis net.Listener) {
	log.Printf("HTTP сервер запущен на %s", s.Server.Addr)
	if err := s.Server.ServeTLS(lis, "", ""); err != nil {
		log.Print(err)
	}
}

func (s *Server) Shutdown() {
	log.Println("Остановка HTTP сервера...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Server.Shutdown(ctx); err != nil {
		log.Printf("Ошибка при завершении сервера: %v", err)
		return
	}

	log.Println("Сервер успешно остановлен")
}
