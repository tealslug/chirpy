package main

import (
  "encoding/json"
  "github.com/google/uuid"
	"log"
  "net/http"
	"time"
)

func (cfg *apiConfig) handleUserCreate (w http.ResponseWriter, r *http.Request) {
    type parameters struct {
      Email string `json:"email"`
    }

    decoder := json.NewDecoder(r.Body)
    params := parameters{}
    err := decoder.Decode(&params)
    if err != nil {
      log.Printf("Error decoding parameters: %s", err)
      respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
      return
    }

    user, err := cfg.db.CreateUser(r.Context(), params.Email)
    if err != nil {
      log.Printf("Unable to create user: %s, %s", params.Email, err)
      respondWithError(w, http.StatusInternalServerError, "Couldn't create user", err)
      return
    }

    type User struct {
      ID        uuid.UUID `json:"id"`
      CreatedAt time.Time `json:"created_at"`
      UpdatedAt time.Time `json:"updated_at"`
      Email     string    `json:"email"`
    }
    type response struct {
      User
    }

    respondWithJSON(w, http.StatusCreated, response{
      User: User{
        ID:        user.ID,
        CreatedAt: user.CreatedAt,
        UpdatedAt: user.UpdatedAt,
        Email:     user.Email,
      },
    })
	}


