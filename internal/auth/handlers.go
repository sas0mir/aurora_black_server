package auth

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// http requests and responses
type Handler struct {
	db *pgxpool.Pool
}

func NewHandler(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	// request reading
	// user search
	// password check

	http.Error(w, "login is not implemented", http.StatusNotImplemented)
}
