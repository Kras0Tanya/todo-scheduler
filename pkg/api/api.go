package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"
)

// nextDateHandler handles GET /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Explicitly check method
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not supported")
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dateStr == "" {
		writeJSONError(w, http.StatusBadRequest, "Date not specified")
		return
	}

	// default current date
	now := time.Now().UTC()
	if nowStr != "" {
		n, err := time.Parse(DateFormat, nowStr)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid 'now' date format")
			return
		}
		now = n
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid repeat rule")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := fmt.Fprint(w, next); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to write response")
	}
}

// taskHandler routes requests based on HTTP methods
func taskHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r, db)
	case http.MethodGet:
		getTaskHandler(w, r, db)
	case http.MethodPut:
		updateTaskHandler(w, r, db)
	case http.MethodDelete:
		deleteTaskHandler(w, r, db)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not supported")
	}
}

// Init registers API handlers in ServeMux
func Init(mux *http.ServeMux, db *sql.DB) {
	// load configuration once
	envPass := os.Getenv("TODO_PASSWORD")
	cfg := AuthConfig{
		Password: envPass,
		Hash:     passwordHash(envPass),
	}

	// public endpoints
	mux.HandleFunc("/api/signin", signinHandler(cfg))
	mux.HandleFunc("/api/nextdate", nextDateHandler)

	// protected endpoints
	mux.HandleFunc("/api/task", authMiddleware(cfg, func(w http.ResponseWriter, r *http.Request) {
		taskHandler(w, r, db)
	}))
	mux.HandleFunc("/api/tasks", authMiddleware(cfg, func(w http.ResponseWriter, r *http.Request) {
		tasksHandler(w, r)
	}))
	mux.HandleFunc("/api/task/done", authMiddleware(cfg, func(w http.ResponseWriter, r *http.Request) {
		doneTaskHandler(w, r, db)
	}))
}
