package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"product-catalog-service/internal/services"
)

func main() {
	ctx := context.Background()

	spannerDatabase := getenv("SPANNER_DATABASE", "projects/local-project/instances/product-catalog-instance/databases/product_catalog")
	grpcAddress := getenv("GRPC_ADDRESS", ":8080")

	app, err := services.New(ctx, services.Options{SpannerDatabase: spannerDatabase})
	if err != nil {
		log.Fatalf("build app: %v", err)
	}
	defer app.Close()

	listener, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		log.Fatalf("listen on %s: %v", grpcAddress, err)
	}

	go func() {
		log.Printf("gRPC server started on %s", grpcAddress)
		if err := app.GRPCServer().Serve(listener); err != nil {
			if !errors.Is(err, grpc.ErrServerStopped) {
			log.Fatalf("serve grpc: %v", err)
			}
		}
	}()

	stopSignal := make(chan os.Signal, 1)
	signal.Notify(stopSignal, os.Interrupt, syscall.SIGTERM)
	<-stopSignal

	shutdownDone := make(chan struct{})
	go func() {
		app.GRPCServer().GracefulStop()
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
		log.Println("graceful shutdown complete")
	case <-time.After(10 * time.Second):
		log.Println("forcing server stop after timeout")
		app.GRPCServer().Stop()
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
