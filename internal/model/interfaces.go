package model

type ConfigProvider interface {
	GetConfig() (*AppConfig, error)
}
