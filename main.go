/*
Code for boot.dev's Learn HTTP Servers.
*/

package main

import _ "github.com/lib/pq"

import (
  "database/sql"
  "encoding/json"
  "fmt"
  "github.com/google/uuid"
  "github.com/joho/godotenv"
  "github.com/tealslug/chirpy/internal/database"
  "log"
  "net/http"
  "os"
  "slices"
  "strings"
  "sync/atomic"
  "time"
)

type apiConfig struct {
  fileserverHits atomic.Int32
  db             *database.Queries
  platform       string
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    cfg.fileserverHits.Add(1)
    next.ServeHTTP(w, r)
  })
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

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
  w.Header().Set("Content-Type", "application/json")
  dat, err := json.Marshal(payload)
  if err != nil {
    log.Printf("Error marshalling JSON: %s", err)
    w.WriteHeader(500)
    return
  }
  w.WriteHeader(code)
  w.Write(dat)
}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
  if err != nil {
    log.Println(err)
  }
  if code > 499 {
    log.Printf("Responding with 5XX error: %s", msg)
  }
  type errorResponse struct {
    Error string `json:"error"`
  }
  respondWithJSON(w, code, errorResponse{
    Error: msg,
  })
}

func main() {
  godotenv.Load()

  dbURL := os.Getenv("DB_URL")
  if dbURL == "" {
    log.Fatal("DB_URL must be set")
  }

  platform := os.Getenv("PLATFORM")
  if platform == "" {
    log.Fatal("PLATFORM must be set")
  }

  dbConn, err := sql.Open("postgres", dbURL)
  if err != nil {
    log.Printf("Error opening DB: %s", err)
    return
  }
  dbQueries := database.New(dbConn)

  apiCfg := apiConfig{
    fileserverHits: atomic.Int32{},
    db:             dbQueries,
    platform:       platform,
  }

  mux := http.NewServeMux()

  mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

  mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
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

    user, err := dbQueries.CreateUser(r.Context(), params.Email)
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
  })

  mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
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
  })

  mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Add("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(http.StatusText(http.StatusOK)))
  })

  mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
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

  mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
    if apiCfg.platform != "dev" {
      w.WriteHeader(http.StatusForbidden)
      w.Write([]byte("Reset is only allowed in dev environment."))
      return
    }

    apiCfg.fileserverHits.Store(0)

    err := dbQueries.Reset(r.Context())
    if err != nil {
       w.WriteHeader(http.StatusInternalServerError)
      w.Write([]byte("Failed to reset the database: " + err.Error()))
      return
    }

    w.WriteHeader(http.StatusOK)
    w.Write([]byte("Hits reset to 0 and database reset to initial state."))
  })

  s := http.Server{
    Handler: mux,
    Addr: ":8080",
  }
  log.Fatal(s.ListenAndServe())
}
