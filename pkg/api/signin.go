package api

import (
	"encoding/json"
	"net/http"
	"os"
)


type signinRequest struct {
	Password string `json:"password"`
}


func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "Этот метод не поддерживается"})
		return
	}
	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": "Неверный формат запроса"})
		return
	}
	if req.Password == "" {
		writeJSON(w, map[string]string{"error": "Пароль не указан"})
		return
	}
	if req.Password != getPasswordFromEnv() {
		writeJSON(w, map[string]string{"error": "Неправильный пароль"})
		return
	}
	token, err := generateToken(req.Password)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]string{"token": token})
}

func getPasswordFromEnv() string {
	return os.Getenv("TODO_PASSWORD")
}