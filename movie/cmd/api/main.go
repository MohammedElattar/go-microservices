package main

import (
	"log"
	"net/http"

	"movieexample.com/movie/internal/controller/movie"
	metadataGateway "movieexample.com/movie/internal/gateway/metadata/http"
	ratingGateway "movieexample.com/movie/internal/gateway/rating/http"
	httpHandler "movieexample.com/movie/internal/handler/http"
)

func main() {
	log.Println("Starting movie service ...")
	metadataGateway := metadataGateway.New("localhost:8000")
	ratingGateway := ratingGateway.New("localhost:8001")
	ctrl := movie.New(metadataGateway, ratingGateway)
	h := httpHandler.New(ctrl)
	http.Handle("/movie", http.HandlerFunc(h.GetMovieDetails))

	if err := http.ListenAndServe(":8005", nil); err != nil {
		panic(err)
	}
}
