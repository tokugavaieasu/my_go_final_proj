package api

import (
	"log"
	"net/http"
	"github.com/tokugavaieasu/my_go_final_proj/pkg/db"
)


type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}


func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	tasks, err := db.Tasks(50, search)
	if err != nil {
		log.Printf("Ошибка получения списка задач: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}