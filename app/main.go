package main

import (
	"beholder/app/internal/controllers"
	"beholder/app/internal/initializers"
	"beholder/app/internal/service"
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	g, gCtx := errgroup.WithContext(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /ping/", controllers.ListenServicePing)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	g.Go(func() error {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	g.Go(func() error {
		<-gCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	})

	grpcServer := controllers.Server{}
	conn, srv, lis, err := initializers.ConnectGRPC("TODO", grpcServer.RegisterFunc())
	if err != nil {
		log.Fatalf("failed to initialize gRPC: %v", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Println("failed to close gRPC connection:", err)
		}
	}()

	g.Go(func() error {
		return srv.Serve(lis)
	})

	g.Go(func() error {
		<-gCtx.Done()
		srv.GracefulStop()
		return nil
	})

	go service.StartWatching(ctx)

	log.Println("server started")
	if err := g.Wait(); err != nil {
		log.Printf("server exited with error: %v\n", err)
	}
}
