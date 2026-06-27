package server

import (
	"bytes"
	"encoding/json"
	"myapp/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeUserService struct {
	users []model.User
	err   error
}

func (f *fakeUserService) List() ([]model.User, error) {
	return f.users, f.err
}

func loginHelper(t *testing.T, handler http.Handler) string {
	t.Helper()
	body := bytes.NewBufferString(`{"login":"admin","password":"123"}`)
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("login failed status: %d", rr.Code)
	}
	var token string
	if err := json.NewDecoder(rr.Body).Decode(&token); err != nil {
		t.Fatalf("Error decod json:%v", err)
	}
	return token
}
func TestDashboardWithToken(t *testing.T) {
	svc := &fakeUserService{
		users: []model.User{
			{Name: "Anton", Email: "aaaa@bk.ru"},
			{Name: "Anton1", Email: "aaaa1@bk.ru"},
		},
		err: nil,
	}
	srv := NewServer(svc, time.Now(), 8080, 10)
	handler := srv.Routes()
	token := loginHelper(t, handler)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Ожидалось %d, получили %d", http.StatusOK, rr.Code)
	}

	var resp model.DashboardResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Error decod response: %v", err)
	}

	if resp.Status != "OK" {
		t.Fatalf("Ожидалось OK, получили %s", resp.Status)
	}
	if resp.Users.Total != len(svc.users) {
		t.Fatalf("Ожидалось %d, получили %d", len(svc.users), resp.Users.Total)
	}
	if len(resp.Users.Preview) != 2 {
		t.Fatalf("Ожидалось 2 пользователя в preview, получили: %d", len(resp.Users.Preview))
	}
}
func TestDashboardWithoutToken(t *testing.T) {
	svc := &fakeUserService{}
	srv := NewServer(svc, time.Now(), 8080, 10)
	handler := srv.Routes()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	handler.ServeHTTP(rr, req)

	body := rr.Body.String()
	t.Logf("Status code:%d", rr.Code)
	t.Logf("Body:%s", body)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("Ожидали %d,получили %d", http.StatusUnauthorized, rr.Code)
	}

	if !strings.Contains(body, "нет токена ") {
		t.Fatalf("Ожидалось увидеть НЕТ ТОКЕНА, получили:%s", body)
	}

}
func TestUsersWithToken(t *testing.T) {
	svc := &fakeUserService{
		users: []model.User{
			{Name: "Anton", Email: "aaaa@bk.ru"},
			{Name: "Anton1", Email: "aaaa1@bk.ru"},
		},
		err: nil,
	}
	srv := NewServer(svc, time.Now(), 8080, 10)
	handler := srv.Routes()
	token := loginHelper(t, handler)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Ожидалось: %d, а получили: %d", http.StatusOK, rr.Code)
	}

	var resp model.PaginatedResponse

	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Ошибка декодирования ответа:%v", err)
	}
	if resp.Meta.Total != len(svc.users) {
		t.Fatalf("Ожидалось %d, а получили: %d", len(svc.users), resp.Meta.Total)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("Ожидалось 1, а получили: %d", len(resp.Data))
	}
	if resp.Data[0].Name != "Anton" {
		t.Fatalf("Ожидалось Anton, а получили: %s", resp.Data[0].Name)
	}
	if resp.Data[0].Email != "aaaa@bk.ru" {
		t.Fatalf("Ожидалось aaaa@bk.ru , а получили: %s", resp.Data[0].Email)
	}

}
func TestUsersWithoutToken(t *testing.T) {
	svc := &fakeUserService{}
	srv := NewServer(svc, time.Now(), 8080, 10)
	handler := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	body := rr.Body.String()
	t.Logf("Status code:%d", rr.Code)
	t.Logf("Body:%s", body)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("Ожидалось: %d, получили: %d", http.StatusUnauthorized, rr.Code)
	}

	if !strings.Contains(body, "нет токена ") {
		t.Fatalf("Ожидалось увидеть НЕТ ТОКЕНА, получили:%s", body)
	}
}
func TestHealth(t *testing.T) {
	svc := &fakeUserService{}
	srv := NewServer(svc, time.Now(), 8080, 10)
	handler := srv.Routes()

	req := httptest.NewRequest("GET", "/health", nil)

	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Ошибка запроса : %v", rr.Code)
	}

	var resp struct {
		Status        string  `json:"status"`
		UptimeSeconds float64 `json:"uptime_seconds"`
	}

	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Errorf("Ошибка чтения запроса:%v", err)
		return
	}

	if resp.Status != "OK" {
		t.Fatalf("Ожидалось OK а получили:%s", resp.Status)
	}

	if resp.UptimeSeconds < 0 {
		t.Fatalf("Время работы не может быть меньше 0,получили:%f", resp.UptimeSeconds)
	}
}
