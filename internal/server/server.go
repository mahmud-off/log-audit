package server

import (
	"fmt"
	"net"

	audit "github.com/mahmud-off/log-audit/pkg/domain"
	"google.golang.org/grpc"
)

type Server struct {
	grpcServer  *grpc.Server
	auditServer audit.AuditServiceServer
}

func NewServer(auditServer audit.AuditServiceServer) *Server {
	return &Server{
		grpcServer:  grpc.NewServer(),
		auditServer: auditServer,
	}
}

func (s *Server) LisetAndServe(port int) error {
	addr := fmt.Sprintf(":%d", port)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		// TODO: logging
		return err
	}

	audit.RegisterAuditServiceServer(s.grpcServer, s.auditServer)

	if err := s.grpcServer.Serve(lis); err != nil {
		//TODO: logging
		return err
	}

	return nil

}
