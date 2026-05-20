package api

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
)


func secretKey() string {
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(pass))
	return fmt.Sprintf("%x", hash)
}

func generateToken(password string) (string, error) {
	if password == "" {
		return "", fmt.Errorf("пароль не может быть пустым")
	}
	key := secretKey()
	if key == "" {
		return "", fmt.Errorf("пароль не задан в переменной окружения")
	}
	if os.Getenv("TODO_PASSWORD") != password {
		return "", fmt.Errorf("неверный пароль")
	}
	claims := jwt.MapClaims{
		"hash": fmt.Sprintf("%x", sha256.Sum256([]byte(password))),
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(key))
}

func validateToken(r *http.Request) bool {
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		return true
	}
	cookie, err := r.Cookie("token")
	if err != nil {
		return false
	}
	tokenStr := cookie.Value
	key := secretKey()
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неверный метод подписи")
		}
		return []byte(key), nil
	})
	if err != nil || !token.Valid {
		return false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	hash, ok := claims["hash"].(string)
	if !ok {
		return false
	}
	expectedHash := fmt.Sprintf("%x", sha256.Sum256([]byte(pass)))
	return hash == expectedHash
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !validateToken(r) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}