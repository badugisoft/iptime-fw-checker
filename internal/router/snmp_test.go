package router

import (
	"testing"

	"github.com/gosnmp/gosnmp"
)

func TestNormalizeIPTimeModel(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"ipTIME BE5100M", "BE5100M"},
		{"iptime ax3000m", "AX3000M"},
		{"  ipTIME   N604SE ", "N604SE"},
		{"BE5100M", "BE5100M"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := normalizeIPTimeModel(tc.in); got != tc.want {
			t.Errorf("normalizeIPTimeModel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestExtractHost(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"http://192.168.33.1", "192.168.33.1", false},
		{"https://192.168.0.1:8443/ui/", "192.168.0.1", false},
		{"192.168.0.1", "192.168.0.1", false},
		{"192.168.0.1:8080", "192.168.0.1", false},
		{"", "", true},
	}
	for _, tc := range tests {
		got, err := extractHost(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("extractHost(%q) err = %v, wantErr %v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("extractHost(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNewSNMPClientV2c(t *testing.T) {
	c, err := NewSNMPClient(SNMPConfig{
		BaseURL:   "http://192.168.33.1/",
		Community: "fw-checker",
	})
	if err != nil {
		t.Fatalf("NewSNMPClient v2c error: %v", err)
	}
	if c.Version() != "2c" || c.Target() != "192.168.33.1:161" || c.BaseURL() != "http://192.168.33.1" {
		t.Fatalf("unexpected client state: version=%s target=%s baseURL=%s", c.Version(), c.Target(), c.BaseURL())
	}

	if _, err := NewSNMPClient(SNMPConfig{BaseURL: "http://192.168.33.1", Version: "2c"}); err == nil {
		t.Fatalf("expected error when community is empty for v2c")
	}
}

func TestNewSNMPClientV3ValidationAndFlags(t *testing.T) {
	// Default auth/priv protocols when passwords are provided
	c, err := NewSNMPClient(SNMPConfig{
		BaseURL:      "http://192.168.33.1",
		User:         "monitor",
		AuthPassword: "authpass123",
		PrivPassword: "privpass123",
	})
	if err != nil {
		t.Fatalf("NewSNMPClient v3 AuthPriv error: %v", err)
	}
	if c.Version() != "3" {
		t.Errorf("Version() = %q, want 3", c.Version())
	}
	if c.authProtocol != gosnmp.SHA || c.privProtocol != gosnmp.AES || c.msgFlags != gosnmp.AuthPriv {
		t.Errorf("unexpected v3 params: auth=%v priv=%v flags=%v", c.authProtocol, c.privProtocol, c.msgFlags)
	}

	// AuthNoPriv with explicit SHA256
	c2, err := NewSNMPClient(SNMPConfig{
		BaseURL:      "http://192.168.33.1",
		Version:      "v3",
		User:         "monitor",
		AuthProtocol: "sha256",
		AuthPassword: "authpass123",
	})
	if err != nil {
		t.Fatalf("NewSNMPClient v3 AuthNoPriv error: %v", err)
	}
	if c2.authProtocol != gosnmp.SHA256 || c2.privProtocol != gosnmp.NoPriv || c2.msgFlags != gosnmp.AuthNoPriv {
		t.Errorf("unexpected v3 AuthNoPriv params: auth=%v priv=%v flags=%v", c2.authProtocol, c2.privProtocol, c2.msgFlags)
	}

	// Priv without Auth should fail
	if _, err := NewSNMPClient(SNMPConfig{
		BaseURL:      "http://192.168.33.1",
		Version:      "3",
		User:         "monitor",
		PrivProtocol: "aes",
		PrivPassword: "privpass123",
	}); err == nil {
		t.Fatalf("expected error when priv is set without auth")
	}

	// Invalid version should fail
	if _, err := NewSNMPClient(SNMPConfig{
		BaseURL: "http://192.168.33.1",
		Version: "1",
	}); err == nil {
		t.Fatalf("expected error for unsupported SNMP version")
	}
}

func TestNewSNMPClientHostPriority(t *testing.T) {
	// Host takes priority over BaseURL for target, while BaseURL is preserved
	c, err := NewSNMPClient(SNMPConfig{
		Host:      "192.168.33.1",
		BaseURL:   "https://router.local:8443",
		Community: "fw-checker",
	})
	if err != nil {
		t.Fatalf("NewSNMPClient with Host+BaseURL error: %v", err)
	}
	if c.Target() != "192.168.33.1:161" {
		t.Errorf("Target() = %q, want 192.168.33.1:161", c.Target())
	}
	if c.BaseURL() != "https://router.local:8443" {
		t.Errorf("BaseURL() = %q, want https://router.local:8443", c.BaseURL())
	}

	// Host alone synthesizes BaseURL
	c2, err := NewSNMPClient(SNMPConfig{
		Host:      "192.168.33.1",
		Community: "fw-checker",
	})
	if err != nil {
		t.Fatalf("NewSNMPClient with Host only error: %v", err)
	}
	if c2.Target() != "192.168.33.1:161" || c2.BaseURL() != "http://192.168.33.1" {
		t.Errorf("unexpected Host-only state: target=%s baseURL=%s", c2.Target(), c2.BaseURL())
	}
}
