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
            log.Printf("Total server hits: %d | %s %s", cfg.fileserverHits.Load(), r.Method, r.URL.Path)
            next.ServeHTTP(w, r) //
        })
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
    serveMux.Handle(fmt.Sprintf("POST %s/validate_chirp", apiPrepend),
        apiCfg.middlewareMetricsInc(http.HandlerFunc(validateChirpHandler)))

    adminPrepend := "/admin"
    serveMux.Handle(fmt.Sprintf("GET %s/metrics", adminPrepend), http.HandlerFunc(apiCfg.metricsHandler))
    serveMux.Handle(fmt.Sprintf("POST %s/reset", adminPrepend), http.HandlerFunc(apiCfg.resetHandler))

    log.Fatal(server.ListenAndServe())
}
