package main

import (
  "encoding/json"
  "github.com/google/uuid"
  "github.com/tealslug/chirpy/internal/auth"
  "net/http"
	"time"
)

func (cfg *apiConfig) handleLogin (w http.ResponseWriter, r *http.Request) {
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

    user, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
    if err != nil {
      respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
      return
    }
		match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
    if err != nil || !match {
      respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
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

    respondWithJSON(w, http.StatusOK, response{
      User: User{
        ID:        user.ID,
        CreatedAt: user.CreatedAt,
        UpdatedAt: user.UpdatedAt,
        Email:     user.Email,
      },
    })
}
