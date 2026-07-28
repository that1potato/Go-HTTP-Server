package main

import (
    "fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
    fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            cfg.fileserverHits.Add(1)
            next.ServeHTTP(w, r) //
        })
}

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

func main() {
    serveMux := http.NewServeMux()
    server := &http.Server{
        Addr: ":8080",
        Handler: serveMux,
    }

    apiCfg := apiConfig{}

    handler := http.FileServer(http.Dir("."))

    apiPrepend := "/api"

    serveMux.Handle("/app/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(handler)))
    serveMux.Handle(fmt.Sprintf("GET %s/healthz", apiPrepend),
        apiCfg.middlewareMetricsInc(http.HandlerFunc(healthzHandler)))
    serveMux.Handle(fmt.Sprintf("GET %s/metrics", apiPrepend), http.HandlerFunc(apiCfg.metricsHandler))
    serveMux.Handle(fmt.Sprintf("POST %s/reset", apiPrepend), http.HandlerFunc(apiCfg.resetHandler))

    log.Fatal(server.ListenAndServe())
}
