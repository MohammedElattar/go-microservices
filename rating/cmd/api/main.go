package main

import (
	"log"
	"net/http"

	"movieexample.com/rating/internal/controller"
	httpPkg "movieexample.com/rating/internal/handler/http"
	"movieexample.com/rating/internal/repository/memory"
)

func main() {
	log.Println("Starting rating service")
	repo := memory.New()
	ctrl := controller.New(repo)
	h := httpPkg.New(ctrl)
	http.Handle("/rating", http.HandlerFunc(h.Handle))

	if err := http.ListenAndServe(":8002", nil); err != nil {
		panic(err)
	}
}
