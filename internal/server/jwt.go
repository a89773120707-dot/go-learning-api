package server

import (
	"encoding/json"
	"fmt"
	"myapp/internal/model"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("my-secret-key-123")

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (s *Server) LoginHandler(w http.ResponseWriter, r *http.Request) {
	type loginRequest struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	var req loginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "request error", http.StatusBadRequest)
		return
	}

	if req.Login != "admin" || req.Password != "123" {
		http.Error(w, "не верный логин пароль", http.StatusUnauthorized)
		return
	}

	claims := &Claims{
		Username: req.Login,
		Role:     "user",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "ошибка создания токена", 500)
		return
	}

	w.Header().Set("content-type", "application/json")
	json.NewEncoder(w).Encode(tokenString)
}
func (s *Server) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	users, err := s.svc.List()
	if err != nil {
		http.Error(w, "Ошибка получения списка", 500)
		return
	}

	total := len(users)
	previewLimit := users
	if total > 3 {
		previewLimit = users[:3]
	} else {
		previewLimit = users
	}

	uptimeSeconds := time.Since(s.serverStart).Seconds()

	resp := model.DashboardResponse{
		Status:        "OK",
		UptimeSeconds: uptimeSeconds,
		Users: model.DashboardUsers{
			Total:   total,
			Preview: previewLimit,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Ошибка отправления данных", http.StatusBadRequest)
		return
	}

}
func (s *Server) JWTMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		authHandler := r.Header.Get("Authorization")
		if authHandler == "" {
			http.Error(w, "нет токена ", http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(authHandler, "Bearer ") {
			http.Error(w, "не верный формат токена", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHandler, "Bearer ")

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "невалидный токен", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
func logMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestStart := time.Now()

		next(w, r)
		elapsed := time.Since(requestStart)
		fmt.Printf("[%s] %s %s\n", elapsed, r.Method, r.URL.Path)
	}
}
