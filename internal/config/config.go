package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	Env               string `yaml:"env"`
	DefaultMaxAttempt int    `yaml:"default_max_attempt"`
}

type DatabaseConfig struct {
	URL      string `yaml:"url"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"db_name"`
	PoolSize int    `yaml:"pool_size"`
}

type ServerConfig struct {
	Port                 int `yaml:"port"`
	ReadTimeoutSec       int `yaml:"read_timeout_sec"`
	ReadHeaderTimeoutSec int `yaml:"read_header_timeout_sec"`
	WriteTimeoutSec      int `yaml:"write_timeout_sec"`
	IdleTimeoutSec       int `yaml:"idle_timeout_sec"`
}

type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Server   ServerConfig   `yaml:"server"`
}

func Load(path string) (*Config, error) {
	appCfg := AppConfig{
		Env:               "dev",
		DefaultMaxAttempt: 3,
	}

	srvCfg := ServerConfig{
		Port:                 8080,
		ReadTimeoutSec:       15,
		ReadHeaderTimeoutSec: 5,
		WriteTimeoutSec:      60,
		IdleTimeoutSec:       180,
	}

	dbCfg := DatabaseConfig{
		URL:      "",
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		DBName:   "distributed_scheldure_dev",
		PoolSize: 10,
	}

	cfg := Config{
		App:      appCfg,
		Server:   srvCfg,
		Database: dbCfg,
	}

	if path != "" {
		//nolint:gosec // путь к конфигу задает доверенный пользователь
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
	}

	if err := applyEnv(&cfg); err != nil {
		return nil, err
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func applyEnv(cfg *Config) error {
	loadStrFromEnv("APP_ENV", &cfg.App.Env)

	if err := loadIntFromEnv("SERVER_PORT", &cfg.Server.Port); err != nil {
		return err
	}

	loadStrFromEnv("DATABASE_URL", &cfg.Database.URL)
	loadStrFromEnv("DATABASE_HOST", &cfg.Database.Host)

	if err := loadIntFromEnv("DATABASE_PORT", &cfg.Database.Port); err != nil {
		return err
	}

	loadStrFromEnv("DATABASE_NAME", &cfg.Database.DBName)
	loadStrFromEnv("DATABASE_USER", &cfg.Database.User)
	loadStrFromEnv("DATABASE_PASSWORD", &cfg.Database.Password)

	if err := loadIntFromEnv("DATABASE_POOL_SIZE", &cfg.Database.PoolSize); err != nil {
		return err
	}

	if err := loadIntFromEnv("SERVER_READ_TIMEOUT_SEC", &cfg.Server.ReadHeaderTimeoutSec); err != nil {
		return err
	}

	if err := loadIntFromEnv("SERVER_READ_HEADER_TIMEOUT_SEC", &cfg.Server.ReadHeaderTimeoutSec); err != nil {
		return err
	}

	if err := loadIntFromEnv("SERVER_IDLE_TIMEOUT_SEC", &cfg.Server.IdleTimeoutSec); err != nil {
		return err
	}

	return nil
}

func validate(c *Config) error {
	if c.App.DefaultMaxAttempt < 1 {
		return fmt.Errorf("default max attempt must be positive. current value %d", c.App.DefaultMaxAttempt)
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be in range 1..65535. current value %d", c.Server.Port)
	}

	if c.Server.ReadTimeoutSec < 1 {
		return fmt.Errorf("server read timeout must be positive. current value %d", c.Server.ReadTimeoutSec)
	}

	if c.Server.ReadHeaderTimeoutSec < 1 {
		return fmt.Errorf("server read header timeout must be positive. current value %d", c.Server.ReadHeaderTimeoutSec)
	}

	if c.Server.WriteTimeoutSec < 1 {
		return fmt.Errorf("server write timeout must be positive. current value %d", c.Server.WriteTimeoutSec)
	}

	if c.Server.IdleTimeoutSec < 1 {
		return fmt.Errorf("server idle timeout must be positive. current value %d", c.Server.IdleTimeoutSec)
	}

	if c.Database.Port < 1 || c.Database.Port > 65535 {
		return fmt.Errorf("database port must be in range 1..65535. current value %d", c.Database.Port)
	}

	if c.Database.PoolSize < 1 {
		return fmt.Errorf("database pool size must be positive. current value %d", c.Database.PoolSize)
	}

	return nil
}

func loadIntFromEnv(key string, dst *int) error {
	val := os.Getenv(key)
	if val == "" {
		return nil
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	*dst = n
	return nil
}

func loadStrFromEnv(key string, dst *string) {
	if val := os.Getenv(key); val != "" {
		*dst = val
	}
}
