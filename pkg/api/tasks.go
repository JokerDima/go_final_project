package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go_final_project/pkg/db"
)

type TasksResponse struct {
	Tasks []*db.TaskResponse `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	search := r.FormValue("search")
	limitStr := r.FormValue("limit")

	limit := 50
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	tasks, err := db.Tasks(limit, search)
	if err != nil {
		writeJSONError(w, "Ошибка получения задач", http.StatusInternalServerError)
		return
	}

	response := TasksResponse{Tasks: tasks}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
