package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/badugisoft/iptime-fw-checker/internal/cache"
	"github.com/badugisoft/iptime-fw-checker/internal/router"
	"github.com/badugisoft/iptime-fw-checker/internal/scraper"
)

type mockRouter struct {
	info    router.FirmwareInfo
	err     error
	baseURL string
}

func (m mockRouter) FetchFirmwareInfo(_ context.Context) (router.FirmwareInfo, error) {
	return m.info, m.err
}

func (m mockRouter) BaseURL() string {
	return m.baseURL
}

type mockScraper struct {
	notes scraper.ReleaseNotes
	err   error
	calls *int
}

func (m mockScraper) FetchReleaseNotes(_ context.Context, _, _, _ string) (scraper.ReleaseNotes, error) {
	if m.calls != nil {
		*m.calls++
	}
	return m.notes, m.err
}

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		latest  string
		current string
		want    bool
	}{
		{"15.35.0", "15.30.0", true},
		{"15.35.0", "15.35.0", false},
		{"15.30.0", "15.35.0", false},
		{"15.35.1", "15.35", true},
		{"v15.35.0", "15.30.0", true},
		{"14.18.0_beta", "14.17.0", true},
	}

	for _, tc := range tests {
		if got := IsNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Errorf("IsNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestHealthAndIndex(t *testing.T) {
	store := cache.NewStore(filepath.Join(t.TempDir(), "cache.json"))
	h := New(store, mockRouter{}, mockScraper{})

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health status = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
}

func TestCheckFirmwareCacheFlow(t *testing.T) {
	store := cache.NewStore(filepath.Join(t.TempDir(), "cache.json"))
	scraperCalls := 0
	h := New(
		store,
		mockRouter{info: router.FirmwareInfo{Model: "AX3000M", CurrentVersion: "15.30.0", LatestVersion: "15.35.0"}},
		mockScraper{
			notes: scraper.ReleaseNotes{
				Model:     "AX3000M",
				Version:   "15.35.0",
				Notes:     []string{"보안 패치"},
				SourceURL: "https://iptime.com/iptime/?page_id=126",
			},
			calls: &scraperCalls,
		},
	)

	// 1st call: cache miss -> scrapes and saves
	req := httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("1st POST /api/check status = %d, want 200", rec.Code)
	}
	var resp checkResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.FromCache || !resp.HasUpdate || scraperCalls != 1 {
		t.Fatalf("unexpected 1st response: %+v (scraperCalls=%d)", resp, scraperCalls)
	}

	// 2nd call: cache hit -> does not scrape again
	req = httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("2nd POST /api/check status = %d, want 200", rec.Code)
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode 2nd response: %v", err)
	}
	if !resp.FromCache || scraperCalls != 1 {
		t.Fatalf("expected cache hit on 2nd call, got %+v (scraperCalls=%d)", resp, scraperCalls)
	}

	// 3rd call with force=true -> scrapes again
	req = httptest.NewRequest(http.MethodPost, "/api/check?force=true", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("force POST /api/check status = %d, want 200", rec.Code)
	}
	if scraperCalls != 2 {
		t.Fatalf("expected scraperCalls = 2 after force=true, got %d", scraperCalls)
	}
}

func TestCheckFirmwareErrors(t *testing.T) {
	store := cache.NewStore(filepath.Join(t.TempDir(), "cache.json"))

	h := New(store, mockRouter{err: router.ErrNotImplemented}, mockScraper{})
	req := httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("not implemented status = %d, want 501", rec.Code)
	}

	h = New(store, mockRouter{err: errors.New("connection refused")}, mockScraper{})
	req = httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("gateway error status = %d, want 502", rec.Code)
	}
}

func TestFirmwareUpdateURL(t *testing.T) {
	store := cache.NewStore(filepath.Join(t.TempDir(), "cache.json"))
	r := mockRouter{
		baseURL: "http://192.168.0.1/",
		info: router.FirmwareInfo{
			Model:          "AX3000M",
			CurrentVersion: "15.30.0",
			LatestVersion:  "15.35.0",
		},
	}
	sc := mockScraper{
		notes: scraper.ReleaseNotes{Notes: []string{"보안 패치"}},
	}
	h := New(store, r, sc)

	req := httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/check status = %d, want 200", rec.Code)
	}

	var checkResp checkResponse
	if err := json.NewDecoder(rec.Body).Decode(&checkResp); err != nil {
		t.Fatalf("decode /api/check failed: %v", err)
	}
	wantURL := "http://192.168.0.1/ui/firmware"
	if checkResp.FirmwareUpdateURL != wantURL {
		t.Fatalf("FirmwareUpdateURL = %q, want %q", checkResp.FirmwareUpdateURL, wantURL)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/cache", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/cache status = %d, want 200", rec.Code)
	}

	var cacheResp struct {
		FirmwareUpdateURL string `json:"firmware_update_url"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&cacheResp); err != nil {
		t.Fatalf("decode /api/cache failed: %v", err)
	}
	if cacheResp.FirmwareUpdateURL != wantURL {
		t.Fatalf("GET /api/cache firmware_update_url = %q, want %q", cacheResp.FirmwareUpdateURL, wantURL)
	}
}

func TestCheckFirmwareSNMPEmptyLatestVersion(t *testing.T) {
	store := cache.NewStore(filepath.Join(t.TempDir(), "cache.json"))
	r := mockRouter{
		baseURL: "http://192.168.33.1",
		info: router.FirmwareInfo{
			Model:          "BE5100M",
			CurrentVersion: "16.00.4",
			LatestVersion:  "",
		},
	}
	sc := mockScraper{
		notes: scraper.ReleaseNotes{
			Model:     "BE5100M",
			Version:   "16.01.2",
			Notes:     []string{"[16.01.2] 무선 안정성 향상"},
			SourceURL: "https://iptime.com/support/downloads/27927",
		},
	}
	h := New(store, r, sc)

	req := httptest.NewRequest(http.MethodPost, "/api/check", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/check status = %d, want 200", rec.Code)
	}

	var resp checkResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.LatestVersion != "16.01.2" || !resp.HasUpdate {
		t.Fatalf("unexpected SNMP check response: %+v", resp)
	}
	if resp.FirmwareUpdateURL != "http://192.168.33.1/ui/firmware" {
		t.Fatalf("FirmwareUpdateURL = %q, want http://192.168.33.1/ui/firmware", resp.FirmwareUpdateURL)
	}
}
