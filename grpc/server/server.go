package server

import (
	"net"

	"codeberg.org/kasefuchs/go-kit/log"
	"google.golang.org/grpc"
)

func New(cfg Config, extra ...grpc.ServerOption) (*grpc.Server, net.Listener, error) {
	opts, err := cfg.ServerOptions()
	if err != nil {
		return nil, nil, err
	}

	lis, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, nil, err
	}

	return grpc.NewServer(append(opts, extra...)...), lis, nil
}

func MustNew(cfg Config, extra ...grpc.ServerOption) (*grpc.Server, net.Listener) {
	srv, lis, err := New(cfg, extra...)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create gRPC server")
	}

	return srv, lis
}
