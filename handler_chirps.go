package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/tealslug/chirpy/internal/database"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func cleanBody(body string) string {
	var clean_words []string
	words := strings.Fields(body)
	for _, word := range words {
		if slices.Contains([]string{"kerfuffle", "sharbert", "fornax"}, strings.ToLower(word)) {
			clean_words = append(clean_words, "****")
			continue
		}
		clean_words = append(clean_words, word)
	}
	return strings.Join(clean_words, " ")
}

func (cfg *apiConfig) handleAddChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserId uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 500, "Something went wrong", err)
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", err)
		return
	}

	cleanedBody := cleanBody(params.Body)
	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{Body: cleanedBody, UserID: params.UserId})
	if err != nil {
		log.Printf("Unable to create chirp: %s, %s, %s", params.Body, params.UserId, err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't create chirp", err)
		return
	}

	respondWithJSON(w, 201, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}

func (cfg *apiConfig) handleListChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.db.ListChirps(r.Context())
	if err != nil {
		log.Printf("Unable to list chirps: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't list chirps", err)
		return
	}

	returnVals := []Chirp{}
	for _, chirp := range chirps {
		returnVals = append(returnVals, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}
	respondWithJSON(w, 200, returnVals)
}
