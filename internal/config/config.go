package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App   AppConfig   `yaml:"app"`
	MySQL MySQLConfig `yaml:"mysql"`
	Redis RedisConfig `yaml:"redis"`
}

type AppConfig struct {
	Name                      string `yaml:"name"`
	Env                       string `yaml:"env"`
	HTTPAddr                  string `yaml:"httpAddr"`
	SessionTTLSeconds         int    `yaml:"sessionTTLSeconds"`
	InitialGold               int64  `yaml:"initialGold"`
	InitialPlots              int    `yaml:"initialPlots"`
	InitialSeedItemID         string `yaml:"initialSeedItemId"`
	InitialSeedQuantity       int64  `yaml:"initialSeedQuantity"`
	InitialFertilizerItemID   string `yaml:"initialFertilizerItemId"`
	InitialFertilizerQuantity int64  `yaml:"initialFertilizerQuantity"`
}

type MySQLConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	MaxOpenConns int    `yaml:"maxOpenConns"`
	MaxIdleConns int    `yaml:"maxIdleConns"`
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	DB       int    `yaml:"db"`
	Password string `yaml:"password"`
}

func Load(path string) (*Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.App.HTTPAddr == "" {
		cfg.App.HTTPAddr = ":8080"
	}
	if cfg.App.SessionTTLSeconds <= 0 {
		cfg.App.SessionTTLSeconds = int((24 * time.Hour).Seconds())
	}
	if cfg.MySQL.MaxOpenConns <= 0 {
		cfg.MySQL.MaxOpenConns = 20
	}
	if cfg.MySQL.MaxIdleConns <= 0 {
		cfg.MySQL.MaxIdleConns = 5
	}
	return &cfg, nil
}

func (c MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&multiStatements=true&charset=utf8mb4&loc=Local",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
	)
}
