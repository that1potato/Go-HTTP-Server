package main

import (
    "net/http"
    "fmt"
)

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    hits := fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())
    w.Write([]byte(hits))
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, r *http.Request){
    cfg.fileserverHits.Store(0)
}

func healthzHandler(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}
