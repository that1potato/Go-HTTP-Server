package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"database/sql"
	"github.com/joho/godotenv"
	"example.com/go-server/internal/database"

	_ "github.com/lib/pq"
)

type apiConfig struct {
    fileserverHits atomic.Int32
    dbQueries *database.Queries
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            cfg.fileserverHits.Add(1)
            log.Printf("Total server hits: %d | %s %s", cfg.fileserverHits.Load(), r.Method, r.URL.Path)
            next.ServeHTTP(w, r) //
        })
}

func main() {
    godotenv.Load() // load from .env

    // connecting to the database
    dbURL := os.Getenv("DB_URL")
    db, err := sql.Open("postgres", dbURL) // *sql.DB: connection-pool manager
    if err != nil {
        log.Fatal("Error connecting to database")
    }
    dbQueries := database.New(db) // *database.Queries: generated SQL methods using db


    // start http server
    serveMux := http.NewServeMux()
    server := &http.Server{
        Addr: ":8080",
        Handler: serveMux,
    }

    apiCfg := apiConfig{dbQueries: dbQueries}

    handler := http.FileServer(http.Dir("."))

    apiPrepend := "/api"
    serveMux.Handle("/app/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(handler)))
    serveMux.Handle(fmt.Sprintf("GET %s/healthz", apiPrepend),
        apiCfg.middlewareMetricsInc(http.HandlerFunc(healthzHandler)))
    serveMux.Handle(fmt.Sprintf("POST %s/validate_chirp", apiPrepend),
        apiCfg.middlewareMetricsInc(http.HandlerFunc(validateChirpHandler)))

    adminPrepend := "/admin"
    serveMux.Handle(fmt.Sprintf("GET %s/metrics", adminPrepend), http.HandlerFunc(apiCfg.metricsHandler))
    serveMux.Handle(fmt.Sprintf("POST %s/reset", adminPrepend), http.HandlerFunc(apiCfg.resetHandler))

    log.Fatal(server.ListenAndServe())
}
