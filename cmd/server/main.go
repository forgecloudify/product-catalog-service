package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"

	pb "github.com/forgecloudify/product-catalog-service/gen/product/v1"
	"github.com/forgecloudify/product-catalog-service/internal/services"
	grpchandler "github.com/forgecloudify/product-catalog-service/internal/transport/grpc/product"
)

func main() {
	ctx := context.Background()

	project := getEnvOrDefault("SPANNER_PROJECT", "test-project")
	instance := getEnvOrDefault("SPANNER_INSTANCE", "test-instance")
	database := getEnvOrDefault("SPANNER_DATABASE", "product-catalog")
	port := getEnvOrDefault("GRPC_PORT", "50051")

	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s", project, instance, database)

	client, err := spanner.NewClient(ctx, dsn)
	if err != nil {
		log.Fatalf("create spanner client: %v", err)
	}
	defer client.Close()

	container := services.NewContainer(client)
	handler := grpchandler.NewProductHandler(container.Commands, container.Queries)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen on :%s: %v", port, err)
	}

	srv := grpc.NewServer()
	pb.RegisterProductServiceServer(srv, handler)

	log.Printf("gRPC server listening on :%s", port)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
