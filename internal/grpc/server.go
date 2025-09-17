package grpc

import (
	"context"
	"log"
	"net"

	pb "github.com/aJLaxzzz/URLShortener/api/proto"
	"github.com/aJLaxzzz/URLShortener/internal/service"
	"github.com/aJLaxzzz/URLShortener/internal/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedShortenerServiceServer
	svc *service.URLService
}

func New(svc *service.URLService) *Server {
	return &Server{svc: svc}
}

func (s *Server) Shorten(ctx context.Context, req *pb.ShortenRequest) (*pb.ShortenResponse, error) {
	if req == nil || req.GetUrl() == "" {
		return nil, status.Error(codes.InvalidArgument, "url is required")
	}

	if !utils.IsValidURL(req.GetUrl()) {
		return nil, status.Error(codes.InvalidArgument, "invalid url format")
	}

	short, err := s.svc.SaveShortURL(req.GetUrl())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to shorten url: %v", err)
	}
	return &pb.ShortenResponse{ShortenedUrl: short}, nil
}

func (s *Server) Resolve(ctx context.Context, req *pb.ResolveRequest) (*pb.ResolveResponse, error) {
	if req == nil || req.GetShortened() == "" {
		return nil, status.Error(codes.InvalidArgument, "shortened is required")
	}
	orig := s.svc.GetOriginalURL(req.GetShortened())
	if orig == "" {
		return nil, status.Error(codes.NotFound, "url not found")
	}
	return &pb.ResolveResponse{OriginalUrl: orig}, nil
}

func StartGRPC(addr string, svc *service.URLService) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	grpcSrv := grpc.NewServer()
	pb.RegisterShortenerServiceServer(grpcSrv, New(svc))
	reflection.Register(grpcSrv)
	log.Printf("gRPC listening at %s", addr)
	return grpcSrv.Serve(lis)
}
