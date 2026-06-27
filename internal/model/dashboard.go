package model

type DashboardResponse struct {
	Status        string         `json:"status"`
	UptimeSeconds float64        `json:"uptime_seconds"`
	Users         DashboardUsers `json:"users"`
}

type DashboardUsers struct {
	Total   int    `json:"total"`
	Preview []User `json:"preview"`
}
