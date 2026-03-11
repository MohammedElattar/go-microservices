package main

import (
	"log"
	"net/http"

	controller "movieexample.com/metadata/internal/controller/metadata"
	httpPkg "movieexample.com/metadata/internal/handler/http"
	"movieexample.com/metadata/internal/repository/memory"
)

func main() {
	log.Println("Starting the movie metadata service ...")
	repo := memory.New()
	ctrl := controller.New(repo)
	h := httpPkg.New(ctrl)
	http.Handle("/metadata", http.HandlerFunc(h.GetMetadata))

	if err := http.ListenAndServe(":8000", nil); err != nil {
		panic(err)
	}
}

