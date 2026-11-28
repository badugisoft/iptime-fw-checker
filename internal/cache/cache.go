package cache

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/badugisoft/iptime-fw-checker/internal/scraper"
)

// Entry represents a cached firmware check result stored on disk.
type Entry struct {
	Model          string                   `json:"model"`
	CurrentVersion string                   `json:"current_version,omitempty"`
	LatestVersion  string                   `json:"latest_version"`
	HasUpdate      bool                     `json:"has_update,omitempty"`
	ReleaseNotes   []string                 `json:"release_notes"`
	Releases       []scraper.VersionRelease `json:"releases,omitempty"`
	SourceURL      string                   `json:"source_url"`
	CheckedAt      string                   `json:"checked_at"`
}

// Store manages reading and writing firmware check cache entries to a JSON file.
type Store struct {
	mu   sync.RWMutex
	path string
}

// NewStore creates a Store backed by the given file path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Load reads the cached entry from disk. Returns nil, nil when the cache file does not exist or is invalid.
func (s *Store) Load() (*Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var entry Entry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, nil
	}
	return &entry, nil
}

// Save persists a cache entry to disk, creating parent directories if needed.
func (s *Store) Save(entry Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if entry.ReleaseNotes == nil {
		entry.ReleaseNotes = []string{}
	}

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// GetIfMatching returns the cached entry only when model, currentVersion, and latestVersion all match.
func (s *Store) GetIfMatching(model, currentVersion, latestVersion string) (*Entry, error) {
	entry, err := s.Load()
	if err != nil || entry == nil {
		return nil, err
	}
	if entry.Model == model && entry.CurrentVersion == currentVersion && entry.LatestVersion == latestVersion {
		return entry, nil
	}
	return nil, nil
}
