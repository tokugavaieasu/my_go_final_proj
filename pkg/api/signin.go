package api

import (
	"encoding/json"
	"net/http"
	"os"
	"log"
)


type signinRequest struct {
	Password string `json:"password"`
}


func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается"})
		return
	}
	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный формат запроса"})
		return
	}
	if req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Пароль не указан"})
		return
	}
	if req.Password != os.Getenv("TODO_PASSWORD") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Неверный пароль"})
		return
	}
	token, err := generateToken(req.Password)
	if err != nil {
		// Здесь внутренняя ошибка
		log.Printf("Ошибка генерации токена: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка сервера"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}