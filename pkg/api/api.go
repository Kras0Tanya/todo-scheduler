package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"
)

// nextDateHandler handles GET /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dateStr == "" {
		http.Error(w, `{"error":"Date not specified"}`, http.StatusBadRequest)
		return
	}

	// current date by default
	now := time.Now().UTC()
	if nowStr != "" {
		if n, err := time.Parse(DateFormat, nowStr); err == nil {
			now = n
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, `{"error":"Invalid repeat rule"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, next)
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
		http.Error(w, `{"error":"Method not supported"}`, http.StatusMethodNotAllowed)
	}
}

// Init registers API handlers in ServeMux
func Init(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/api/signin", signinHandler)

	// protected endpoints
	mux.HandleFunc("/api/task", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		taskHandler(w, r, db)
	}))
	mux.HandleFunc("/api/tasks", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		tasksHandler(w, r)
	}))
	mux.HandleFunc("/api/task/done", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		doneTaskHandler(w, r, db)
	}))

	// nextdate remains open (for testing)
	mux.HandleFunc("/api/nextdate", nextDateHandler)
}
