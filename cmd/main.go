package main

import (
	"log"
	"net"
	"net/http"

	pb "github.com/aJLaxzzz/URLShortener/api/proto"
	handler "github.com/aJLaxzzz/URLShortener/internal/app"
	"github.com/aJLaxzzz/URLShortener/internal/config"
	grpcsrv "github.com/aJLaxzzz/URLShortener/internal/grpc"
	"github.com/gorilla/mux"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Init()
	h := handler.NewHandler(cfg.Service)

	r := mux.NewRouter()
	r.HandleFunc("/shorten", h.ShortenURL).Methods("POST")
	r.HandleFunc("/{shortened}", h.GetOriginalURL).Methods("GET")

	var g errgroup.Group

	g.Go(func() error {
		log.Println("Starting HTTP server on :8080 storage:", cfg.Storage)
		return http.ListenAndServe(":8080", r)
	})

	g.Go(func() error {
		lis, err := net.Listen("tcp", ":50051")
		if err != nil {
			return err
		}
		grpcServer := grpc.NewServer()
		pb.RegisterShortenerServiceServer(grpcServer, grpcsrv.New(cfg.Service))
		log.Println("Starting gRPC server on :50051")
		return grpcServer.Serve(lis)
	})

	if err := g.Wait(); err != nil {
		log.Fatal(err)
	}
}
