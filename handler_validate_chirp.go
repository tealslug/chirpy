package main

import (
  "encoding/json"
	"log"
  "net/http"
  "slices"
  "strings"
)

func cleanBody (body string) string {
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

func handleValidateChirp(w http.ResponseWriter, r *http.Request) {
  type parameters struct {
    Body string `json:"body"`
  }

  decoder := json.NewDecoder(r.Body)
  params := parameters{}
  err := decoder.Decode(&params)
  if err != nil {
    log.Printf("Error decoding parameters: %s", err)
    respondWithError(w, 500, "Something went wrong", err)
    return
  }

  if (len(params.Body) > 140) {
    respondWithError(w, 400, "Chirp is too long", err)
    return 
  }

  type returnVals struct {
    CleanedBody string `json:"cleaned_body"`
  }
  respondWithJSON(w, 200, returnVals{
    CleanedBody: cleanBody(params.Body),
  })
}


