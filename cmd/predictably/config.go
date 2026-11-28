package main

import (
	"errors"
	"fmt"
	"strconv"
)

type config struct {
	port          int
	dataDir       string
	adminPassword string
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{port: 8080, dataDir: "data", adminPassword: getenv("ADMIN_PASSWORD")}
	if cfg.adminPassword == "" {
		return config{}, errors.New("ADMIN_PASSWORD is not set: set it to the password for the admin login")
	}
	if dir := getenv("DATA_DIR"); dir != "" {
		cfg.dataDir = dir
	}
	if p := getenv("PORT"); p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return config{}, fmt.Errorf("PORT=%q is not a port number between 1 and 65535", p)
		}
		cfg.port = port
	}
	return cfg, nil
}
