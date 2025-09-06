package api

import (
	"net/http"

	"github.com/Kras0Tanya/todo-scheduler/pkg/db"
)

// TasksResp represents the response structure for /api/tasks
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler handles GET requests to /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, map[string]string{"error": "Метод не поддерживается"})
		return
	}

	limit := 50 // default limit as recommended (10-50)
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(limit, search)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
