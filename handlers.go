package main

import (
    "net/http"
    "fmt"
)

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type", "text/html")
    html_body := fmt.Sprintf(
        `<html>
          <body>
            <h1>Welcome, Chirpy Admin</h1>
            <p>Chirpy has been visited %d times!</p>
          </body>
        </html>`,
        cfg.fileserverHits.Load())
    w.Write([]byte(html_body))
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request){
    cfg.fileserverHits.Store(0)
}

func healthzHandler(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}
