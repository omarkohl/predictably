package main

import (
	"strings"
	"testing"
)

func envFrom(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoadConfigRefusesToStartWithoutAdminPassword(t *testing.T) {
	_, err := loadConfig(envFrom(map[string]string{}))

	if err == nil || !strings.Contains(err.Error(), "ADMIN_PASSWORD") {
		t.Fatalf("err = %v, want an error naming ADMIN_PASSWORD", err)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(envFrom(map[string]string{"ADMIN_PASSWORD": "secret"}))
	if err != nil {
		t.Fatal(err)
	}

	want := config{port: 8080, dataDir: "data", adminPassword: "secret"}
	if cfg != want {
		t.Errorf("cfg = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigReadsAllVariables(t *testing.T) {
	cfg, err := loadConfig(envFrom(map[string]string{
		"ADMIN_PASSWORD": "secret",
		"PORT":           "9001",
		"DATA_DIR":       "/var/lib/predictably",
	}))
	if err != nil {
		t.Fatal(err)
	}

	want := config{port: 9001, dataDir: "/var/lib/predictably", adminPassword: "secret"}
	if cfg != want {
		t.Errorf("cfg = %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigRejectsAnInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "65536", "-1"} {
		t.Run(port, func(t *testing.T) {
			_, err := loadConfig(envFrom(map[string]string{"ADMIN_PASSWORD": "x", "PORT": port}))

			if err == nil || !strings.Contains(err.Error(), "PORT") {
				t.Errorf("err = %v, want an error naming PORT", err)
			}
		})
	}
}
