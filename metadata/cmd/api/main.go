package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"movieexample.com/metadata/cmd/gen"
	controller "movieexample.com/metadata/internal/controller/metadata"
	grpcHandler "movieexample.com/metadata/internal/handler/grpc"
	"movieexample.com/metadata/internal/repository/memory"
	discovery "movieexample.com/pkg/dicovery"
	"movieexample.com/pkg/dicovery/consul"
)

const serviceName = "metadata"

func main() {
	var port int
	flag.IntVar(&port, "port", 8081, "Port")
	flag.Parse()

	log.Printf("Starting the metadata service on port %d", port)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	registry, err := consul.New("localhost:8500")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	instanceID := discovery.GenerateInstanceID(serviceName)
	err = registry.Register(ctx, instanceID, serviceName, addr)
	if err != nil {
		panic(err)
	}

	go func() {
		for {
			if err := registry.ReportHealthyState(ctx, instanceID, serviceName); err != nil {
				log.Printf("failed to report health status for service %s with address %s\n", serviceName, addr)
			}

			time.Sleep(1 * time.Second)
		}
	}()
	defer registry.Deregister(ctx, instanceID, serviceName)
	repo := memory.New()
	ctrl := controller.New(repo)
	h := grpcHandler.New(ctrl)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()

	gen.RegisterMetadataServiceServer(srv, h)

	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}
