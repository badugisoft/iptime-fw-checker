package cache

import (
	"path/filepath"
	"testing"

	"github.com/badugisoft/iptime-fw-checker/internal/scraper"
)

func TestStoreSaveLoadAndMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "cache.json")
	store := NewStore(path)

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if got != nil {
		t.Fatalf("Load() on missing file = %+v, want nil", got)
	}

	want := Entry{
		Model:          "AX3000M",
		CurrentVersion: "15.30.0",
		LatestVersion:  "15.35.0",
		HasUpdate:      true,
		ReleaseNotes:   []string{"보안 취약점 패치", "EasyMesh 안정성 개선"},
		Releases: []scraper.VersionRelease{
			{
				Version:   "15.35.0",
				Date:      "2026.11.01",
				Notes:     []string{"보안 취약점 패치", "EasyMesh 안정성 개선"},
				SourceURL: "https://iptime.com/support/downloads/1",
			},
		},
		SourceURL: "https://iptime.com/support/downloads/1",
		CheckedAt: "2026-11-28T13:30:00+09:00",
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() unexpected error: %v", err)
	}

	matched, err := store.GetIfMatching("AX3000M", "15.30.0", "15.35.0")
	if err != nil {
		t.Fatalf("GetIfMatching() unexpected error: %v", err)
	}
	if matched == nil || matched.Model != want.Model || matched.LatestVersion != want.LatestVersion {
		t.Fatalf("GetIfMatching() = %+v, want %+v", matched, want)
	}

	mismatched, err := store.GetIfMatching("AX3000M", "15.32.0", "15.35.0")
	if err != nil {
		t.Fatalf("GetIfMatching() mismatch unexpected error: %v", err)
	}
	if mismatched != nil {
		t.Fatalf("GetIfMatching() mismatch = %+v, want nil", mismatched)
	}
}
