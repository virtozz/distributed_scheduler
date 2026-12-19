package config_test

import (
	"os"
	"testing"

	"github.com/virtozz/distributed-scheduler/internal/config"
)

func TestLoad_DBNameFromYAML(t *testing.T) {
	cfg, err := config.Load("config_test.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.DBName != "from_file" {
		t.Errorf("got %s, want %s", cfg.Database.DBName, "from_file")
	}
}

func TestLoad_EnvOverrideYAML(t *testing.T) {
	want := "test"
	err := os.Setenv("DATABASE_NAME", want)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load("config_test.yaml")
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Database.DBName != want {
		t.Errorf("got %s, want %s", cfg.Database.DBName, want)
	}
}
