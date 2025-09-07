package api

import (
	"net/http"

	"github.com/Kras0Tanya/todo-scheduler/pkg/db"
)

const defaultTaskLimit = 50 // recommended limit (10–50)

// TasksResp represents the response structure for /api/tasks
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler handles GET requests to /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not supported")
		return
	}

	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(defaultTaskLimit, search)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, TasksResp{Tasks: tasks})
}
