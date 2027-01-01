package routes

import (
	"github.com/Dumpioop/Gossip-with-go/backend/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(h *handlers.Handler) func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/health", h.Health)
	}
}
