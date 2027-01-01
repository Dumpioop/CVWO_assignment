package router

import (
	"net/http"

	"github.com/Dumpioop/Gossip-with-go/backend/internal/api"
	"github.com/Dumpioop/Gossip-with-go/backend/internal/routes"
	"github.com/go-chi/chi/v5"
)

func SetupRouter() chi.Router {
	r := chi.NewRouter()
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		api.ErrorJSON(w, http.StatusNotFound, "Status not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		api.ErrorJSON(w, http.StatusMethodNotAllowed, "Method not allowed")
	})
	setUpRoutes(r)
	return r
}

func setUpRoutes(r chi.Router) {
	r.Group(routes.GetRoutes())
}
