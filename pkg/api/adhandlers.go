package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Kras0Tanya/todo-scheduler/pkg/db"
)

// writeJSON serializes data into JSON and sends the response
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"Error serializing response"}`, http.StatusInternalServerError)
	}
}

// writeJSONError sends an error response with the given status code
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	writeJSON(w, map[string]string{"error": msg})
}

// checkDate validates and corrects the task date
func checkDate(task *db.Task) error {
	now := time.Now().UTC()
	nowStr := now.Format(DateFormat)

	// if the date is empty, set the current date
	if task.Date == "" {
		task.Date = nowStr
	}

	// parse the date
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format")
	}

	// if the date is earlier than today, set the current date
	if t.Before(now) {
		task.Date = nowStr
	}

	// check repeat rule
	if task.Repeat != "" {
		if _, err := NextDate(now, task.Date, task.Repeat); err != nil {
			return fmt.Errorf("invalid repeat rule")
		}
	}

	return nil
}

// addTaskHandler handles POST request for adding a task
func addTaskHandler(w http.ResponseWriter, r *http.Request, dbConn *sql.DB) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if task.Title == "" {
		writeJSONError(w, http.StatusBadRequest, "Task title not specified")
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]string{"id": fmt.Sprintf("%d", id)})
}

// getTaskHandler handles GET request for retrieving a task
func getTaskHandler(w http.ResponseWriter, r *http.Request, dbConn *sql.DB) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "ID not specified")
		return
	}

	task, err := db.GetTask(dbConn, id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Task not found")
		return
	}

	writeJSON(w, task)
}

// updateTaskHandler handles PUT request for updating a task
func updateTaskHandler(w http.ResponseWriter, r *http.Request, dbConn *sql.DB) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if task.ID == "" {
		writeJSONError(w, http.StatusBadRequest, "ID not specified")
		return
	}
	if task.Title == "" {
		writeJSONError(w, http.StatusBadRequest, "Task title not specified")
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.UpdateTask(dbConn, &task); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]string{}) // empty JSON on success
}

// doneTaskHandler handles POST request for marking a task as done
func doneTaskHandler(w http.ResponseWriter, r *http.Request, dbConn *sql.DB) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "ID not specified")
		return
	}

	task, err := db.GetTask(dbConn, id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "Task not found")
		return
	}

	now := time.Now().UTC()

	if task.Repeat == "" {
		if err := db.DeleteTask(dbConn, id); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid repeat rule")
			return
		}
		if err := db.UpdateDate(dbConn, next, id); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	writeJSON(w, map[string]string{}) // empty JSON on success
}

// deleteTaskHandler handles DELETE request for removing a task
func deleteTaskHandler(w http.ResponseWriter, r *http.Request, dbConn *sql.DB) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "ID not specified")
		return
	}

	if err := db.DeleteTask(dbConn, id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]string{}) // empty JSON on success
}
