package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	discovery "movieexample.com/pkg/dicovery"
	"movieexample.com/pkg/dicovery/consul"
	"movieexample.com/rating/internal/controller"
	httpPkg "movieexample.com/rating/internal/handler/http"
	"movieexample.com/rating/internal/repository/memory"
)

const serviceName = "rating"

func main() {
	var port int
	flag.IntVar(&port, "port", 8082, "Port")
	flag.Parse()

	log.Printf("Starting the rating service on port %d", port)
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
	h := httpPkg.New(ctrl)
	http.Handle("/rating", http.HandlerFunc(h.Handle))

	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		panic(err)
	}
}
