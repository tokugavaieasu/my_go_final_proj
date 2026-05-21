package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"github.com/tokugavaieasu/my_go_final_proj/pkg/db"
)


func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ошибка десериализации JSON"})
		return
	}
	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}
	if err := validateAndFixTask(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("Ошибка добавления задачи: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": fmt.Sprint(id)})
}

func validateAndFixTask(task *db.Task) error {
	now := time.Now()
	today := now.Format(DateFormat)
	now, _ = time.Parse(DateFormat, today)
	if task.Date == "" || task.Date == "today" {
		task.Date = today
		if task.Repeat != "" {
			_, err := NextDate(now, today, task.Repeat)
			if err != nil {
				return err
			}
		}
		return nil
	}
	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}
	if task.Repeat != "" {
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}
	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = today
		} else {
			nextDate, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = nextDate
		}
	}
	return nil
}