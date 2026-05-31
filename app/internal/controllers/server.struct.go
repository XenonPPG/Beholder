package controllers

import (
	beholder "beholder/gen/beholder_inner_v1"

	"google.golang.org/grpc"
)

type Server struct {
	beholder.UnimplementedBeholderInnerServiceServer
}

func (s *Server) RegisterFunc() func(server *grpc.Server) {
	return func(server *grpc.Server) {
		beholder.RegisterBeholderInnerServiceServer(server, s)
	}
}
