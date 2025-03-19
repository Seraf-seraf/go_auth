package interceptors

import (
	"context"
	"google.golang.org/grpc/peer"
	"log"
	"net"
)

type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

func GetIP(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return UnknownIP
	}

	addr, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		log.Println(addr)
		return p.Addr.String()
	}

	return addr
}

var UnknownIP = "unknown"
