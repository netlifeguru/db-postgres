package postgres

import (
	"testing"
	"time"

	"github.com/netlifeguru/db"
)

func TestNormalizeConfigAppliesDefaults(t *testing.T) {
	t.Parallel()

	got := normalizeConfig(db.Config{})

	if got.Identifier != defaultIdentifier {
		t.Fatalf("expected identifier %q, got %q", defaultIdentifier, got.Identifier)
	}
	if got.Host != defaultHost {
		t.Fatalf("expected host %q, got %q", defaultHost, got.Host)
	}
	if got.Port != defaultPort {
		t.Fatalf("expected port %d, got %d", defaultPort, got.Port)
	}
	if got.MaxConns != defaultMaxConns {
		t.Fatalf("expected max conns %d, got %d", defaultMaxConns, got.MaxConns)
	}
	if got.MinConns != defaultMinConns {
		t.Fatalf("expected min conns %d, got %d", defaultMinConns, got.MinConns)
	}
	if got.MaxConnIdleTime != defaultMaxConnIdleTime {
		t.Fatalf("expected idle time %s, got %s", defaultMaxConnIdleTime, got.MaxConnIdleTime)
	}
	if got.MaxConnLifetime != defaultMaxConnLifetime {
		t.Fatalf("expected lifetime %s, got %s", defaultMaxConnLifetime, got.MaxConnLifetime)
	}
	if got.ConnectTimeout != defaultConnectTimeout {
		t.Fatalf("expected connect timeout %s, got %s", defaultConnectTimeout, got.ConnectTimeout)
	}
	if got.HealthCheckPeriod != defaultHealthCheckPeriod {
		t.Fatalf("expected health check %s, got %s", defaultHealthCheckPeriod, got.HealthCheckPeriod)
	}
	if got.SSLMode != defaultSSLMode {
		t.Fatalf("expected ssl mode %q, got %q", defaultSSLMode, got.SSLMode)
	}
	if got.TimeZone != defaultTimeZone {
		t.Fatalf("expected timezone %q, got %q", defaultTimeZone, got.TimeZone)
	}
}

func TestNormalizeConfigPreservesExplicitValues(t *testing.T) {
	t.Parallel()

	cfg := db.Config{
		Identifier:        "Main",
		Host:              "db.internal",
		Port:              15432,
		MaxConns:          11,
		MinConns:          3,
		MaxConnIdleTime:   time.Minute,
		MaxConnLifetime:   2 * time.Hour,
		ConnectTimeout:    7 * time.Second,
		HealthCheckPeriod: 9 * time.Second,
		SSLMode:           "require",
		TimeZone:          "Europe/Bratislava",
	}

	got := normalizeConfig(cfg)

	if got.Identifier != "main" {
		t.Fatalf("expected normalized identifier main, got %q", got.Identifier)
	}
	if got.Host != cfg.Host || got.Port != cfg.Port || got.MaxConns != cfg.MaxConns || got.MinConns != cfg.MinConns {
		t.Fatalf("unexpected normalized config: %#v", got)
	}
	if got.MaxConnIdleTime != cfg.MaxConnIdleTime || got.MaxConnLifetime != cfg.MaxConnLifetime || got.ConnectTimeout != cfg.ConnectTimeout || got.HealthCheckPeriod != cfg.HealthCheckPeriod {
		t.Fatalf("unexpected duration values: %#v", got)
	}
	if got.SSLMode != cfg.SSLMode || got.TimeZone != cfg.TimeZone {
		t.Fatalf("unexpected string values: %#v", got)
	}
}

func TestNormalizeConfigMinConnsCappedToMaxConns(t *testing.T) {
	t.Parallel()

	got := normalizeConfig(db.Config{MaxConns: 2, MinConns: 5})
	if got.MinConns != 2 {
		t.Fatalf("expected min conns capped to 2, got %d", got.MinConns)
	}
}

func TestNormalizeConfigNegativeMinConnsUsesDefault(t *testing.T) {
	t.Parallel()

	got := normalizeConfig(db.Config{MinConns: -5})
	if got.MinConns != defaultMinConns {
		t.Fatalf("expected default min conns %d, got %d", defaultMinConns, got.MinConns)
	}
}

func TestNormalizeIdentifier(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "default"},
		{"spaces", "   ", "default"},
		{"trim lower", "  Main  ", "main"},
		{"http prefix", "http://Example.COM/", "example.com"},
		{"https prefix", "https://Example.COM/", "example.com"},
		{"loopback", "127.0.0.1", "localhost"},
		{"loopback port", "127.0.0.1:5432", "localhost:5432"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeIdentifier(tt.in)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
