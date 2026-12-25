package main

import (
  "encoding/json"
  "github.com/google/uuid"
  "github.com/tealslug/chirpy/internal/database"
  "github.com/tealslug/chirpy/internal/auth"
  "net/http"
	"time"
)

func (cfg *apiConfig) handleUserCreate (w http.ResponseWriter, r *http.Request) {
    type parameters struct {
      Email string `json:"email"`
			Password string `json:"password"`
    }

    decoder := json.NewDecoder(r.Body)
    params := parameters{}
    err := decoder.Decode(&params)
    if err != nil {
      respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
      return
    }

		hashedPassword, err := auth.HashPassword(params.Password)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Unable to hash password", err)
			return
		}

    user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
			Email:          params.Email,
			HashedPassword: hashedPassword,
		})
    if err != nil {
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


