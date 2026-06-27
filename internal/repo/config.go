package repo

import (
	"encoding/json"
	"fmt"
	"myapp/internal/model"
	"os"
)

type FileConfigProvider struct {
	Path string
}

func NewFileConfigProvider(path string) *FileConfigProvider {
	return &FileConfigProvider{
		Path: path,
	}
}

func (f *FileConfigProvider) GetConfig() (*model.AppConfig, error) {
	return LoadConfig(f.Path)
}

func LoadConfig(path string) (*model.AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("чтение конфига: %w", err)
	}
	var cfg model.AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("парсинг JSON: %w", err)
	}
	return &cfg, nil
}
