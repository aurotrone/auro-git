package server

import (
	"github.com/aurotrone/auro-git/internal/log"
	"github.com/aurotrone/auro-git/internal/praefect/config"
	"github.com/aurotrone/auro-git/internal/praefect/service"
	"github.com/aurotrone/auro-git/proto/go/gitalypb"
)

// Server is a ServerService server
type Server struct {
	gitalypb.UnimplementedServerServiceServer
	conf   config.Config
	logger log.Logger
	conns  service.Connections
	checks []service.CheckFunc
}

// NewServer creates a new instance of a grpc ServerServiceServer
func NewServer(conf config.Config, logger log.Logger, conns service.Connections, checks []service.CheckFunc) gitalypb.ServerServiceServer {
	s := &Server{
		conf:   conf,
		logger: logger,
		conns:  conns,
		checks: checks,
	}

	return s
}
