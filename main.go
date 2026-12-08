/*
Code for boot.dev's Learn HTTP Servers.
*/

package main

import _ "github.com/lib/pq"

import (
	"database/sql"
  "encoding/json"
  "fmt"
	"github.com/joho/godotenv"
  "github.com/tealslug/chirpy/internal/database"
  "log"
  "net/http"
	"os"
	"slices"
	"strings"
  "sync/atomic"
)

type apiConfig struct {
  fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    cfg.fileserverHits.Add(1)
    next.ServeHTTP(w, r)
  })
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
    dat, err := json.Marshal(payload)
    if err != nil {
      log.Printf("Error marshalling JSON: %s", err)
      respondWithError(w, 500, "Something went wrong")
      return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    w.Write(dat)
}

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

func respondWithError(w http.ResponseWriter, code int, msg string) {
    type returnVals struct {
      Error string `json:"error"`
    }
    respBody := returnVals{
      Error: msg,
    }

    dat, err := json.Marshal(respBody)
    if err != nil {
      log.Printf("Error marshalling JSON: %s", err)
      w.WriteHeader(500)
      return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    w.Write(dat)
}

func main() {
	godotenv.Load()
  dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Printf("Error opening DB: %s", err)
		return
	}
  dbQueries := database.New(db)
	_ = dbQueries

  mux := http.NewServeMux()
  apiCfg := apiConfig{}

  mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

  mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, req *http.Request) {
    type parameters struct {
        Body string `json:"body"`
    }

    decoder := json.NewDecoder(req.Body)
    params := parameters{}
    err := decoder.Decode(&params)
    if err != nil {
      log.Printf("Error decoding parameters: %s", err)
      respondWithError(w, 500, "Something went wrong")
      return
    }

    if (len(params.Body) > 140) {
      respondWithError(w, 400, "Chirp is too long")
      return 
    }

    type returnVals struct {
      CleanedBody string `json:"cleaned_body"`
    }
    respondWithJSON(w, 200, returnVals{
      CleanedBody: cleanBody(params.Body),
    })
  })

  mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(http.StatusText(http.StatusOK)))
  })

  mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, req *http.Request) {
    w.Header().Add("Content-Type", "text/html; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(fmt.Sprintf(`
      <html>
        <body>
          <h1>Welcome, Chirpy Admin</h1>
          <p>Chirpy has been visited %d times!</p>
        </body>
      </html>`,
      apiCfg.fileserverHits.Load())))
  })

  mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, req *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    apiCfg.fileserverHits.Store(0)
  })

  s := http.Server{
    Handler: mux,
    Addr: ":8080",
  }
  log.Fatal(s.ListenAndServe())
}
