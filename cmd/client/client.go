package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"myapp/internal/model"
	"net/http"
	"time"
)

const (
	url      = "http://localhost:8080/"
	login    = "admin"
	password = "123"
)

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}
type Client struct {
	baseUrl    string
	token      string
	httpClient *http.Client
}

func NewClient(url string) *Client {
	return &Client{
		baseUrl: url,
		token:   "",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}
func (c *Client) DashboardGet() (*model.DashboardResponse, error) {
	url := c.baseUrl + "dashboard"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса:%v", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка respons:%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("токен невалидный или просрочен:%v", resp.Status)
		}
		return nil, fmt.Errorf("ошибка сервера: %s", resp.Status)
	}

	var respResult model.DashboardResponse

	if err := json.NewDecoder(resp.Body).Decode(&respResult); err != nil {
		return nil, fmt.Errorf("ошибка запроса:%v", err)
	}

	return &respResult, nil
}
func (c *Client) Login(login, password string) error {
	url := c.baseUrl + "login"
	reqLogin := loginRequest{
		Login:    login,
		Password: password,
	}

	data, err := json.Marshal(reqLogin)
	if err != nil {
		log.Printf("Ошибка парсинга:%v", err)
		return err

	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		log.Printf("Ошибка запроса:%v", err)
		return err
	}

	req.Header.Set("content-type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Printf("Ошибка запроса:%v", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ошибка логина:%v", respBody)

	}

	var token string
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		log.Printf("Ошибка чтения ответа:%v", err)
		return err
	}

	c.token = token
	return nil
}

func (c *Client) GetUsers(page, limit int) (*model.PaginatedResponse, error) {
	url := fmt.Sprintf("%susers?page=%d&limit=%d", c.baseUrl, page, limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса:%v", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ошибка respons:%v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("токен невалидный или просрочен:%v", resp.Status)
		}
		return nil, fmt.Errorf("ошибка сервера: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка body :%v", err)
	}

	var response model.PaginatedResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа  :%v", err)
	}

	return &response, nil
}
func (c *Client) PrintUsers(resp model.PaginatedResponse) {
	fmt.Printf("текущая страница - %d | всего страниц - %d\n  лимит - %d | всего пользователей - %d\n", resp.Meta.Page, resp.Meta.Pages, resp.Meta.Limit, resp.Meta.Total)

	if len(resp.Data) == 0 {
		fmt.Println("Пользователей на странице нет")
		return
	}

	for i, user := range resp.Data {
		fmt.Printf("номер-%d\n имя-%s\n email-%s\n", i+1, user.Name, user.Email)
	}

}
func main() {
	c := NewClient(url)
	if err := c.Login(login, password); err != nil {
		log.Fatalf("Логин: %v", err)
	}
	fmt.Println("Логин OK")
	page := 1
	limit := 1
	for {

		resp, err := c.GetUsers(page, limit)
		if err != nil {
			log.Fatalf("GetUsers: %v", err)
		}
		c.PrintUsers(*resp)

		if page >= resp.Meta.Pages {
			break
		}
		page++

	}

	fmt.Println("==== DASHBOARD ====")
	dash, err := c.DashboardGet()
	if err != nil {
		fmt.Printf("Ошибка запроса:%v ", err)
		return
	}

	fmt.Printf("status: %s\n uptime_seconds: %v\n total: %d\n preview: %v",
		dash.Status, dash.UptimeSeconds, dash.Users.Total, dash.Users.Preview)

}
