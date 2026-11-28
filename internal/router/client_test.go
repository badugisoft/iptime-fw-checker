package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeIPTimeVersion(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"16.004", "16.00.4"},
		{"16.012", "16.01.2"},
		{"15.35.0", "15.35.0"},
		{" 16.008 ", "16.00.8"},
	}
	for _, tc := range tests {
		if got := normalizeIPTimeVersion(tc.in); got != tc.want {
			t.Errorf("normalizeIPTimeVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestClientFetchFirmwareInfo(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<script>window.env = { PRODUCT: "be5100m" };</script>`))
		case "/cgi/service.cgi":
			if r.Header.Get("Referer") == "" {
				t.Errorf("missing Referer header")
			}
			var req rpcRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode rpc request: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			switch req.Method {
			case "session/login":
				http.SetCookie(w, &http.Cookie{Name: "efm_session_id", Value: "test-session"})
				_, _ = w.Write([]byte(`{"result":"done"}`))
			case "firmware/info":
				c, err := r.Cookie("efm_session_id")
				if err != nil || c.Value != "test-session" {
					t.Fatalf("missing session cookie on firmware/info")
				}
				_, _ = w.Write([]byte(`{"result":{"version":"16.004"}}`))
			case "firmware/version/latest":
				_, _ = w.Write([]byte(`{"result":"16.012"}`))
			case "session/logout":
				_, _ = w.Write([]byte(`{"result":"done"}`))
			default:
				t.Fatalf("unexpected RPC method: %s", req.Method)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := NewClient(ts.URL, "admin", "secret")
	info, err := client.FetchFirmwareInfo(context.Background())
	if err != nil {
		t.Fatalf("FetchFirmwareInfo() error: %v", err)
	}
	if info.Model != "BE5100M" || info.CurrentVersion != "16.00.4" || info.LatestVersion != "16.01.2" {
		t.Fatalf("FetchFirmwareInfo() = %+v, unexpected values", info)
	}
}
