package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"golang.org/x/time/rate"

	_ "embed"

	_ "modernc.org/sqlite"
)

const PokemonNumberZeroBased int = 963

//go:embed migrations/2026_10_1_pokemon.sql
var ddl string

var limiter = rate.NewLimiter(rate.Every(1*time.Minute), 10)

func getDb(dbPath string) (*sql.DB, error) {
	ctx := context.Background()

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// create tables
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		return nil, err
	}

	return db, nil
}

func HandleRoot(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

type GetPokemonResponse struct {
	Hints []string `json:"hints"`
	ID    int      `json:"id"`
}

func HandleGetPokemon(w http.ResponseWriter, r *http.Request) {
	if !limiter.Allow() {
		log.Println("Rate limit exceeded in HandleGetPokemon")
		http.Error(
			w,
			"Sorry, the server is overloaded right now :(... Try again soon!",
			http.StatusTooManyRequests,
		)
		return
	}
	randomId := rand.Intn(PokemonNumberZeroBased)
	baseDb, err := getDb("pokemon.db")
	if err != nil {
		log.Printf("Error opening DB in HandleGetPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	queries := New(baseDb)
	pokemon, err := queries.GetPokemonById(context.Background(), int64(randomId))
	if err != nil {
		log.Printf("Error fetching Pokemon by ID in HandleGetPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	response, err := GeneratePokemonHints(pokemon)
	if err != nil {
		log.Printf("Error generating hints in HandleGetPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	apiResponse := GetPokemonResponse{Hints: response.Hints, ID: int(pokemon.ID)}
	w.Header().Set("Content-Type", "application/json")
	j, err := json.Marshal(apiResponse)
	if err != nil {
		log.Printf("Error marshaling JSON in HandleGetPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(j)
	log.Printf("Successfully served Pokemon ID %d in HandleGetPokemon\n", pokemon.ID)
}

type CheckPokemonRequest struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type CheckPokemonResponse struct {
	Success     bool    `json:"success"`
	CorrectName *string `json:"correct_name"`
	ImgUrl      string  `json:"image_url"`
}

func HandleCheckPokemon(w http.ResponseWriter, r *http.Request) {
	if !limiter.Allow() {
		log.Println("Rate limit exceeded in HandleCheckPokemon")
		http.Error(
			w,
			"Sorry, the server is overloaded right now :(... Try again soon!",
			http.StatusTooManyRequests,
		)
		return
	}
	var req CheckPokemonRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("Error decoding request in HandleCheckPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}
	baseDb, err := getDb("pokemon.db")
	if err != nil {
		log.Printf("Error opening DB in HandleCheckPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	queries := New(baseDb)
	pokemon, err := queries.GetPokemonById(context.Background(), int64(req.ID))
	if err != nil {
		log.Printf("Error fetching Pokemon by ID in HandleCheckPokemon: %v\n", err)
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}
	var correctName *string
	var success bool = false
	if strings.EqualFold(pokemon.Name, strings.TrimSpace(req.Name)) {
		success = true
		correctName = nil
		log.Printf("Correct guess for Pokemon ID %d: %s\n", pokemon.ID, pokemon.Name)
	} else {
		correctName = &pokemon.Name
		log.Printf("Incorrect guess for Pokemon ID %d: got '%s', expected '%s'\n", pokemon.ID, req.Name, pokemon.Name)
	}
	apiResponse := CheckPokemonResponse{Success: success, CorrectName: correctName, ImgUrl: pokemon.ImgUrl}
	w.Header().Set("Content-Type", "application/json")
	j, err := json.Marshal(apiResponse)
	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
	}
	w.WriteHeader(http.StatusOK)
	w.Write(j)
}
