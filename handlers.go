package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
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

func validateChirpHandler(w http.ResponseWriter, r *http.Request){
    type requestBody struct {
        Body string `json:"body"`
    }
    type errorResponse struct {
        Error string `json:"error"`
    }
    type validResponse struct {
        CleanedBody string `json:"cleaned_body"`
    }

    // decode the request body
    decoder := json.NewDecoder(r.Body)
    request := requestBody{}
    err := decoder.Decode(&request)
    if err != nil {
        log.Printf("Error decoding request")
        response := errorResponse{Error: "Error decoding request"}
        data, err := json.Marshal(response)
        if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
			w.WriteHeader(500)
			return
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(400)
        w.Write(data)
        return
    }

    // invalid if request too long: > 140 char
    if len(request.Body) > 140 {
        log.Printf("Request too long")
        response := errorResponse{Error: "Request too long"}
        data, err := json.Marshal(response)
        if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
			w.WriteHeader(500)
			return
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(400)
        w.Write(data)
        return
    }

    // cleanup
    words := map[string]bool{
	"kerfuffle": true,
	"sharbert":  true,
	"fornax":    true,
    }
    replacement := "****"
    splitted := strings.Split(request.Body, " ")
    for i, word := range splitted {
        if words[strings.ToLower(word)] {
            splitted[i] = replacement
        }
    }
    cleanedUpBody := strings.Join(splitted, " ")

    response := validResponse{CleanedBody: cleanedUpBody}
    data, err := json.Marshal(response)
    if err != nil {
			log.Printf("Error marshalling JSON: %s", err)
			w.WriteHeader(500)
			return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    w.Write(data)
}

// helper functions
func decodeJSON(r io.Reader, dst any) error {
	return json.NewDecoder(r).Decode(dst)
}
