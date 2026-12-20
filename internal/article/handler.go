package article

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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
		writeError(w, http.StatusBadRequest, "body must be a valid JSON")
		return in, false
	}

	if errs := in.Validate(); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "validation failed", "fields": errs})
		return in, false
	}

	return in, true
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "id must be a number greater than 0")
		return 0, false
	}
	return id, true
}

func writeAffected(w http.ResponseWriter, result sql.Result, err error) {
	if err != nil {
		serverError(w, err)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		serverError(w, err)
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "article not found")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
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

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.PathValue("limit"))
	if err != nil || limit < 1 {
		writeError(w, http.StatusBadRequest, "limit must be a number greater than 0")
		return
	}
	offset, err := strconv.Atoi(r.PathValue("offset"))
	if err != nil || offset < 0 {
		writeError(w, http.StatusBadRequest, "offset must be 0 or a positive number")
		return
	}

	rows, err := h.db.QueryContext(r.Context(),
		"SELECT id, title, content, category, status FROM posts ORDER BY id LIMIT ? OFFSET ?",
		limit, offset)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()

	articles := []Article{} // empty result must be [], not null
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status); err != nil {
			serverError(w, err)
			return
		}
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, articles)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	var a Article
	err := h.db.QueryRowContext(r.Context(),
		"SELECT id, title, content, category, status FROM posts WHERE id = ?", id).
		Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Status)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "article not found")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, a)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	in, ok := readInput(w, r)
	if !ok {
		return
	}

	result, err := h.db.ExecContext(r.Context(),
		"UPDATE posts SET title = ?, content = ?, category = ?, status = ? WHERE id = ?",
		in.Title, in.Content, in.Category, in.Status, id)
	writeAffected(w, result, err)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	result, err := h.db.ExecContext(r.Context(), "DELETE FROM posts WHERE id = ?", id)
	writeAffected(w, result, err)
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /article/{$}", h.create)
	mux.HandleFunc("GET /article/{limit}/{offset}", h.list)
	mux.HandleFunc("GET /article/{id}", h.get)
	mux.HandleFunc("PUT /article/{id}", h.update)
	mux.HandleFunc("DELETE /article/{id}", h.delete)
}
