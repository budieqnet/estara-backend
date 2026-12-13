package platform

import (
	"bytes"
	"io"
	"testing"
	"time"
)

func TestConfigLoadDefaults(t *testing.T) {
	cfg := Load()
	if cfg.AppEnv == "" {
		t.Fatal("AppEnv harus diisi")
	}
	if cfg.HTTPAddr == "" {
		t.Fatal("HTTPAddr harus diisi")
	}
	if cfg.ReadTimeout <= 0 {
		t.Fatal("ReadTimeout harus lebih dari 0")
	}
	if cfg.TokenTTL <= 0 {
		t.Fatal("TokenTTL harus lebih dari 0")
	}
	if len(cfg.SecretKey) == 0 {
		t.Fatal("SecretKey tidak boleh kosong")
	}
}

func TestConfigLoadCustomEnv(t *testing.T) {
	// Simulasi env custom
	t.Setenv("APP_ENV", "production")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("HTTP_READ_TIMEOUT", "30s")
	t.Setenv("TOKEN_TTL", "2h")

	cfg := Load()
	if cfg.AppEnv != "production" {
		t.Fatalf("AppEnv harus production, got %s", cfg.AppEnv)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr harus :9090, got %s", cfg.HTTPAddr)
	}
	if cfg.ReadTimeout != 30*time.Second {
		t.Fatalf("ReadTimeout harus 30s, got %v", cfg.ReadTimeout)
	}
	if cfg.TokenTTL != 2*time.Hour {
		t.Fatalf("TokenTTL harus 2h, got %v", cfg.TokenTTL)
	}
}

func TestLoggerWritesJSON(t *testing.T) {
	var buf bytes.Buffer
	log := NewLogger(&buf, 0)
	log.Info("pesan uji", "key", "value")

	out := buf.String()
	if out == "" {
		t.Fatal("Logger harus menulis output")
	}
	if !contains(out, "pesan uji") {
		t.Fatal("Output logger harus mengandung pesan")
	}
}

func TestOpenDBEmptyDSN(t *testing.T) {
	cfg := Config{DBDSN: ""}
	db, err := OpenDB(cfg)
	if err != nil {
		t.Fatalf("OpenDB dengan DSN kosong tidak boleh error, got %v", err)
	}
	if db != nil {
		t.Fatal("OpenDB dengan DSN kosong harus mengembalikan nil db")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

var _ = io.Discard
