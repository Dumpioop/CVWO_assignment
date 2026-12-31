// Package api holds the reply shape used by every endpoint,
// so React frontend only has to learn it once
package api

import (
	"log"
	"net/http"

	"encoding/json"
)

type successBody struct {
	Data any `json:"data"`
}

type errorBody struct {
	Error string `json:"error"`
}

// SuccessJSON sends data to client under "data" key, with given status code
func SuccessJSON(w http.ResponseWriter, status int, data any) {
	write(w, status, successBody{Data: data})
}

// ErrorJSON sends error message to client under "error" key, with given status code
func ErrorJSON(w http.ResponseWriter, status int, err string) {
	write(w, status, errorBody{Error: err})
}

// converts body to JSON and sends it as reponse
func write(w http.ResponseWriter, status int, body any) {
	// Marshal first: once the status is sent, a failure can no longer return a 500.
	b, err := json.Marshal(body)
	if err != nil {
		log.Printf("encode json: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}
