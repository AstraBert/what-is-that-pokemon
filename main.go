package main

import (
	"log"
	"net/http"

	"github.com/rs/cors"
)

func main() {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir("./static/"))

	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))
	mux.HandleFunc("GET /", HandleRoot)
	mux.HandleFunc("GET /hints", HandleGetPokemon)
	mux.HandleFunc("POST /checks", HandleCheckPokemon)
	handler := cors.New(cors.Options{AllowedOrigins: []string{"https://what-is-that-pokemon.my.id"}, Debug: true}).Handler(mux)

	log.Print("starting server on :4000")

	err := http.ListenAndServe(":4000", handler)
	log.Fatal(err)

}
