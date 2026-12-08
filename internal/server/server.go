package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/badugisoft/iptime-fw-checker/internal/cache"
	"github.com/badugisoft/iptime-fw-checker/internal/router"
	"github.com/badugisoft/iptime-fw-checker/internal/scraper"
	"github.com/badugisoft/iptime-fw-checker/web"
)

type routerURLProvider interface {
	BaseURL() string
}

// Server serves the web UI and firmware check API endpoints.
type Server struct {
	cache   *cache.Store
	router  router.Fetcher
	scraper scraper.Fetcher
	mux     *http.ServeMux
	now     func() time.Time
}

type checkResponse struct {
	Model             string                   `json:"model"`
	CurrentVersion    string                   `json:"current_version"`
	LatestVersion     string                   `json:"latest_version"`
	HasUpdate         bool                     `json:"has_update"`
	ReleaseNotes      []string                 `json:"release_notes"`
	Releases          []scraper.VersionRelease `json:"releases,omitempty"`
	SourceURL         string                   `json:"source_url"`
	FirmwareUpdateURL string                   `json:"firmware_update_url,omitempty"`
	CheckedAt         string                   `json:"checked_at"`
	FromCache         bool                     `json:"from_cache"`
}

// New creates a configured HTTP handler for the application.
func New(cacheStore *cache.Store, routerFetcher router.Fetcher, scraperFetcher scraper.Fetcher) http.Handler {
	s := &Server{
		cache:   cacheStore,
		router:  routerFetcher,
		scraper: scraperFetcher,
		mux:     http.NewServeMux(),
		now:     time.Now,
	}

	s.mux.HandleFunc("GET /", s.handleIndex)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/cache", s.handleGetCache)
	s.mux.HandleFunc("POST /api/check", s.handleCheck)

	return s.mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	content, err := fs.ReadFile(web.StaticFS, "static/index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "정적 UI를 불러올 수 없습니다.")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) firmwareUpdateURL() string {
	provider, ok := s.router.(routerURLProvider)
	if !ok {
		return ""
	}
	base := strings.TrimRight(strings.TrimSpace(provider.BaseURL()), "/")
	if base == "" {
		return ""
	}
	return base + "/ui/firmware"
}

func (s *Server) handleGetCache(w http.ResponseWriter, _ *http.Request) {
	entry, err := s.cache.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("캐시 조회 실패: %v", err))
		return
	}
	payload := map[string]any{"cached": entry}
	if url := s.firmwareUpdateURL(); url != "" {
		payload["firmware_update_url"] = url
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "true"

	info, err := s.router.FetchFirmwareInfo(r.Context())
	if err != nil {
		if errors.Is(err, router.ErrNotImplemented) {
			writeError(w, http.StatusNotImplemented, err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, fmt.Sprintf("공유기 조회 실패: %v", err))
		return
	}

	latest := strings.TrimSpace(info.LatestVersion)
	hasUpdate := latest != "" && IsNewerVersion(latest, info.CurrentVersion)

	if !force && latest != "" {
		cached, err := s.cache.GetIfMatching(info.Model, info.CurrentVersion, latest)
		if err == nil && cached != nil {
			notes := cached.ReleaseNotes
			if notes == nil {
				notes = []string{}
			}
			writeJSON(w, http.StatusOK, checkResponse{
				Model:             cached.Model,
				CurrentVersion:    info.CurrentVersion,
				LatestVersion:     cached.LatestVersion,
				HasUpdate:         hasUpdate,
				ReleaseNotes:      notes,
				Releases:          cached.Releases,
				SourceURL:         cached.SourceURL,
				FirmwareUpdateURL: s.firmwareUpdateURL(),
				CheckedAt:         cached.CheckedAt,
				FromCache:         true,
			})
			return
		}
	}

	release, err := s.scraper.FetchReleaseNotes(r.Context(), info.Model, info.CurrentVersion, latest)
	if err != nil {
		if errors.Is(err, scraper.ErrNotImplemented) {
			writeError(w, http.StatusNotImplemented, err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, fmt.Sprintf("릴리즈 노트 수집 실패: %v", err))
		return
	}

	if latest == "" {
		latest = strings.TrimSpace(release.Version)
		if latest == "" {
			latest = info.CurrentVersion
		}
		hasUpdate = IsNewerVersion(latest, info.CurrentVersion)
	}

	notes := release.Notes
	if notes == nil {
		notes = []string{}
	}
	checkedAt := s.now().Format(time.RFC3339)

	entry := cache.Entry{
		Model:          info.Model,
		CurrentVersion: info.CurrentVersion,
		LatestVersion:  latest,
		HasUpdate:      hasUpdate,
		ReleaseNotes:   notes,
		Releases:       release.Releases,
		SourceURL:      release.SourceURL,
		CheckedAt:      checkedAt,
	}
	if err := s.cache.Save(entry); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("캐시 저장 실패: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, checkResponse{
		Model:             entry.Model,
		CurrentVersion:    entry.CurrentVersion,
		LatestVersion:     entry.LatestVersion,
		HasUpdate:         entry.HasUpdate,
		ReleaseNotes:      entry.ReleaseNotes,
		Releases:          entry.Releases,
		SourceURL:         entry.SourceURL,
		FirmwareUpdateURL: s.firmwareUpdateURL(),
		CheckedAt:         entry.CheckedAt,
		FromCache:         false,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}
