package model

type ServiceConfig struct {
	Name    string `json:"name"`
	DelayMs int    `json:"delay_ms"`
}

type ServerConfig struct {
	Port               int `json:"port"`
	ShutdownTimeoutSec int `json:"shutdown_timeout_sec"`
}

type AppConfig struct {
	AppName  string          `json:"app_name"`
	Server   *ServerConfig   `json:"server"`
	Services []ServiceConfig `json:"services"`
}
