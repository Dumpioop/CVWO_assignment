package handlers

import (
	"log"
	"net/http"

	"github.com/Dumpioop/Gossip-with-go/backend/internal/api"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

func (h *Handler) Health(w http.ResponseWriter, req *http.Request) {
	if err := h.pool.Ping(req.Context()); err != nil {
		log.Printf("Service Unavailable: %v", err)
		api.ErrorJSON(w, http.StatusServiceUnavailable, "Service Unavailable")
		return
	}
	api.SuccessJSON(w, http.StatusOK, map[string]string{"status": "OK"})
}
