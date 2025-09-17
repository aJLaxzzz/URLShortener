package grpc

import (
	"context"
	"testing"
	"time"

	pb "github.com/aJLaxzzz/URLShortener/api/proto"
	"github.com/aJLaxzzz/URLShortener/internal/repository"
	"github.com/aJLaxzzz/URLShortener/internal/service"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNew(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	assert.NotNil(t, grpcServer)
	assert.Equal(t, svc, grpcServer.svc)
}

func TestServer_Shorten_Success(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	ctx := context.Background()
	originalURL := "https://example.com"

	resp, err := grpcServer.Shorten(ctx, &pb.ShortenRequest{Url: originalURL})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.GetShortenedUrl())
}

func TestServer_Shorten_EmptyURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	ctx := context.Background()

	resp, err := grpcServer.Shorten(ctx, &pb.ShortenRequest{Url: ""})

	assert.Error(t, err)
	assert.Nil(t, resp)

	statusErr, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, statusErr.Code())
}

func TestServer_Shorten_InvalidURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	ctx := context.Background()

	resp, err := grpcServer.Shorten(ctx, &pb.ShortenRequest{Url: "invalid-url"})

	assert.Error(t, err)
	assert.Nil(t, resp)

	statusErr, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, statusErr.Code())
}

func TestServer_Resolve_Success(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	ctx := context.Background()
	originalURL := "https://example.com"
	shortURL, _ := svc.SaveShortURL(originalURL)

	resp, err := grpcServer.Resolve(ctx, &pb.ResolveRequest{Shortened: shortURL})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, originalURL, resp.GetOriginalUrl())
}

func TestServer_Resolve_NotFound(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)
	grpcServer := New(svc)

	ctx := context.Background()

	resp, err := grpcServer.Resolve(ctx, &pb.ResolveRequest{Shortened: "nonexistent"})

	assert.Error(t, err)
	assert.Nil(t, resp)

	statusErr, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.NotFound, statusErr.Code())
}

func TestStartGRPC(t *testing.T) {
	store := repository.NewURLStore()
	svc := service.NewURLService(store)

	done := make(chan error, 1)
	go func() {
		err := StartGRPC(":0", svc)
		done <- err
	}()

	time.Sleep(100 * time.Millisecond)

	select {
	case err := <-done:
		t.Logf("Server stopped with error: %v", err)
	default:
		t.Log("Server is running")
	}
}
