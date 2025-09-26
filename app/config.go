package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config структура для конфига
type Config struct {
	DB struct {
		POSTGRES_HOST     string `yaml:"POSTGRES_HOST"`
		POSTGRES_DB       string `yaml:"POSTGRES_DB"`
		POSTGRES_USERNAME string `yaml:"POSTGRES_USERNAME"`
		POSTGRES_PASSWORD string `yaml:"POSTGRES_PASSWORD"`
	} `yaml:"db"`
}

// getEnv возвращает переменную окружения или fallback
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// LoadConfig загружает конфиг из embed и env
func LoadConfig(config_file []byte) (Config, error) {
	var c Config
	err := yaml.Unmarshal(config_file, &c)
	if err != nil {
		return c, err
	}

	// перезаписываем ENV если есть
	c.DB.POSTGRES_USERNAME = getEnv("POSTGRES_USERNAME", c.DB.POSTGRES_USERNAME)
	c.DB.POSTGRES_PASSWORD = getEnv("POSTGRES_PASSWORD", c.DB.POSTGRES_PASSWORD)
	c.DB.POSTGRES_HOST = getEnv("POSTGRES_HOST", c.DB.POSTGRES_HOST)
	c.DB.POSTGRES_DB = getEnv("POSTGRES_DB", c.DB.POSTGRES_DB)

	return c, nil
}
