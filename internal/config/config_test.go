package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg := Load(filepath.Join(t.TempDir(), "missing.env"))
	if cfg.RouterURL != "http://192.168.0.1" {
		t.Errorf("RouterURL = %q, want http://192.168.0.1", cfg.RouterURL)
	}
	if cfg.RouterUser != "admin" {
		t.Errorf("RouterUser = %q, want admin", cfg.RouterUser)
	}
	if cfg.SNMPPort != 161 {
		t.Errorf("SNMPPort = %d, want 161", cfg.SNMPPort)
	}
	if cfg.UseSNMP() {
		t.Errorf("UseSNMP() = true, want false")
	}
}

func TestLoadDotEnvAndEnvPrecedence(t *testing.T) {
	envFile := filepath.Join(t.TempDir(), ".env")
	content := `
ROUTER_URL=http://192.168.33.1/
ROUTER_SNMP_PORT=1161
ROUTER_SNMP_VERSION=v2c
ROUTER_SNMP_COMMUNITY=fw-checker
`
	if err := os.WriteFile(envFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	t.Setenv("ROUTER_SNMP_PORT", "2161")

	cfg := Load(envFile)
	if cfg.RouterURL != "http://192.168.33.1" {
		t.Errorf("RouterURL = %q, want http://192.168.33.1", cfg.RouterURL)
	}
	if cfg.SNMPPort != 2161 {
		t.Errorf("SNMPPort = %d, want 2161 (env override)", cfg.SNMPPort)
	}
	if cfg.SNMPVersion != "v2c" {
		t.Errorf("SNMPVersion = %q, want v2c", cfg.SNMPVersion)
	}
	if cfg.SNMPCommunity != "fw-checker" {
		t.Errorf("SNMPCommunity = %q, want fw-checker", cfg.SNMPCommunity)
	}
	if !cfg.UseSNMP() {
		t.Errorf("UseSNMP() = false, want true")
	}
}

func TestLoadSNMPInvalidPortFallsBackTo161(t *testing.T) {
	t.Setenv("ROUTER_SNMP_PORT", "not-a-port")
	t.Setenv("ROUTER_SNMP_USER", "snmpuser")

	cfg := Load("")
	if cfg.SNMPPort != 161 {
		t.Errorf("SNMPPort = %d, want 161", cfg.SNMPPort)
	}
	if !cfg.UseSNMP() {
		t.Errorf("UseSNMP() = false, want true when SNMPUser is set")
	}
}

func TestLoadRouterHostAndURLPriority(t *testing.T) {
	// ROUTER_HOST only -> synthesizes http://ROUTER_HOST
	t.Setenv("ROUTER_HOST", "192.168.33.1")
	t.Setenv("ROUTER_URL", "")
	cfg := Load("")
	if cfg.RouterHost != "192.168.33.1" {
		t.Errorf("RouterHost = %q, want 192.168.33.1", cfg.RouterHost)
	}
	if cfg.RouterURL != "http://192.168.33.1" {
		t.Errorf("RouterURL = %q, want http://192.168.33.1", cfg.RouterURL)
	}

	// Both ROUTER_HOST and ROUTER_URL set -> preserved independently
	t.Setenv("ROUTER_HOST", "192.168.33.1")
	t.Setenv("ROUTER_URL", "https://192.168.33.1:8443/")
	cfgBoth := Load("")
	if cfgBoth.RouterHost != "192.168.33.1" || cfgBoth.RouterURL != "https://192.168.33.1:8443" {
		t.Errorf("unexpected both config: Host=%q URL=%q", cfgBoth.RouterHost, cfgBoth.RouterURL)
	}

	// ROUTER_URL only -> backward compatible
	t.Setenv("ROUTER_HOST", "")
	t.Setenv("ROUTER_URL", "http://192.168.10.1/")
	cfgURLOnly := Load("")
	if cfgURLOnly.RouterHost != "" || cfgURLOnly.RouterURL != "http://192.168.10.1" {
		t.Errorf("unexpected URL-only config: Host=%q URL=%q", cfgURLOnly.RouterHost, cfgURLOnly.RouterURL)
	}
}
