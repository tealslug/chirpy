/*
Code for boot.dev's Learn HTTP Servers.
*/

package main

import _ "github.com/lib/pq"

import (
  "database/sql"
  "github.com/joho/godotenv"
  "github.com/tealslug/chirpy/internal/database"
  "log"
  "net/http"
  "os"
  "sync/atomic"
)

type apiConfig struct {
  fileserverHits atomic.Int32
  db             *database.Queries
  platform       string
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

  mux.HandleFunc("GET /admin/metrics", apiCfg.handleMetrics)
  mux.HandleFunc("POST /admin/reset", apiCfg.handleReset)

  mux.HandleFunc("GET /api/healthz", handlerHealthz)
  mux.HandleFunc("POST /api/users", apiCfg.handleUserCreate)
  mux.HandleFunc("GET /api/chirps", apiCfg.handleListChirps)
  mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handleGetChirp)
  mux.HandleFunc("POST /api/chirps", apiCfg.handleAddChirp)
  mux.HandleFunc("POST /api/login", apiCfg.handleLogin)

  mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))

  s := http.Server{
    Handler: mux,
    Addr: ":8080",
  }
  log.Fatal(s.ListenAndServe())
}
