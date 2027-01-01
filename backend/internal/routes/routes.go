package routes

import (
	"net/http"

	"github.com/Dumpioop/Gossip-with-go/backend/internal/api"
	"github.com/go-chi/chi/v5"
)

func GetRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
			api.SuccessJSON(w, http.StatusOK, map[string]string{"status": "OK"})
		})
	}
}
