package server

import (
	"context"
	"encoding/json"
	"fmt"
	"myapp/internal/model"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"
)

type UserLister interface {
	List() ([]model.User, error)
}
type Server struct {
	svc                UserLister
	serverStart        time.Time
	addr               string
	shutdownTimeoutSec int
}

func NewServer(svc UserLister, serverStart time.Time, port int, timeout int) *Server {

	return &Server{
		svc:                svc,
		serverStart:        serverStart,
		addr:               fmt.Sprintf(":%d", port),
		shutdownTimeoutSec: timeout,
	}
}

func (s *Server) Run() error {
	mux := s.Routes()
	srv := &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	go func() {
		fmt.Println("Сервер запущен на порту: 8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	<-stop
	fmt.Println("\nПолучен сигнал, завершаюсь...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.shutdownTimeoutSec)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Ошибка при завершении: %v\n", err)
	}
	fmt.Println("Сервер остановлен")

	return nil

}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", logMiddleware(s.LoginHandler))

	mux.HandleFunc("/health", logMiddleware(func(w http.ResponseWriter, r *http.Request) {

		uptimeSeconds := time.Since(s.serverStart).Seconds()

		type Respons struct {
			Status         string  `json:"status"`
			Uptime_seconds float64 `json:"uptime_seconds"`
		}
		resp := Respons{
			Status:         "OK",
			Uptime_seconds: uptimeSeconds,
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, "Ошибка отправления данных", http.StatusBadRequest)
			return
		}
	}))

	mux.HandleFunc("/users", logMiddleware(s.JWTMiddleware(func(w http.ResponseWriter, r *http.Request) {
		data, err := s.svc.List()
		if err != nil {
			http.Error(w, "Ошибка получения списка", 500)
			return
		}

		pageStr := r.URL.Query().Get("page")
		page := 1
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}

		limitStr := r.URL.Query().Get("limit")
		limit := 1
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}

		total := len(data)
		start := (page - 1) * limit
		end := start + limit

		var pageUsers []model.User
		if start > total {
			pageUsers = []model.User{}
		} else {
			if end > total {
				end = total
			}
			pageUsers = data[start:end]
		}
		pages := (total + limit - 1) / limit
		meta := model.PageMeta{
			Page:  page,
			Limit: limit,
			Total: total,
			Pages: pages,
		}

		resp := model.PaginatedResponse{
			Data: pageUsers,
			Meta: meta,
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, "Ошибка отправления данных", http.StatusBadRequest)
			return
		}
	})))

	mux.HandleFunc("/dashboard", logMiddleware(s.JWTMiddleware(s.DashboardHandler)))

	return mux
}
