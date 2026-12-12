package server

import (
	"codeberg.org/kasefuchs/go-kit/cert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type Config struct {
	Address string       `koanf:"address"`
	TLS     *cert.Config `koanf:"tls"`
}

func (c Config) ServerOptions() ([]grpc.ServerOption, error) {
	opts := make([]grpc.ServerOption, 0, 1)

	if c.TLS != nil {
		tlsCfg, err := c.TLS.TLSConfig()
		if err != nil {
			return nil, err
		}

		opts = append(opts, grpc.Creds(credentials.NewTLS(tlsCfg)))
	}

	return opts, nil
}
