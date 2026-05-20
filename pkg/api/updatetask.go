package api

import (
	"encoding/json"
	"net/http"
	"github.com/tokugavaieasu/my_go_final_proj/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка с JSON"})
		return
	}
	if task.ID == 0 {
		writeJSON(w, map[string]string{"error": "Нет id"})
		return
	}
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "У задачи нет заголовка"})
		return
	}
	if err := validateAndFixTask(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, struct{}{})
}