package article

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error, please try again later.")
}

func readInput(w http.ResponseWriter, r *http.Request) (Input, bool) {
	var in Input
	body := http.MaxBytesReader(w, r.Body, 1<<20) // max 1 mb
	if err := json.NewDecoder(body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "body must a valid JSON")
		return in, false
	}

	return in, true
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := readInput(w, r)
	if !ok {
		return
	}

	_, err := h.db.ExecContext(r.Context(),
		"INSERT INTO posts (title, content, category, status) VALUES (?,?,?,?)",
		in.Title, in.Content, in.Category, in.Status)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, struct{}{})
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /article/{$}", h.create)
}
