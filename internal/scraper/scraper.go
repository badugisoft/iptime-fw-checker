package scraper

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const BaseURL = "https://iptime.com/support/downloads"

// ErrNotImplemented indicates the official site scraper has not been implemented yet.
var ErrNotImplemented = errors.New(
	"scraper.Scraper.FetchReleaseNotes()는 공식 사이트 HTML 구조에 맞춰 구현이 필요합니다. docs/IMPLEMENTATION.md의 3.2절을 참고하세요.",
)

var (
	articleEntryRe = regexp.MustCompile(`(?s)<a[^>]*href="(/support/downloads/\d+)"[^>]*>(.*?)</a>`)
	rowTitleRe     = regexp.MustCompile(`<span class="mob-row-title">([^<]+)</span>`)
	rowDateRe      = regexp.MustCompile(`<span class="mob-row-meta">\s*<span>([^<]+)</span>`)
	titleVersionRe = regexp.MustCompile(`(\d+\.\d+(?:\.\d+)?)`)
	proseBlockRe   = regexp.MustCompile(`(?s)<div class="prose-md">(.*?)</div>\s*</div>`)
	tokenRe        = regexp.MustCompile(`(?s)<[^>]+>|[^<]+`)
	multiSpaceRe   = regexp.MustCompile(`[ \t\r\n]+`)
)

// NoteItem represents a structured line/block parsed from firmware release notes.
type NoteItem struct {
	Kind  string `json:"kind"`            // "heading", "paragraph", or "bullet"
	Level int    `json:"level,omitempty"` // 1-based nesting depth for bullets
	Text  string `json:"text"`
}

// VersionRelease holds release notes for a single firmware version.
type VersionRelease struct {
	Version   string     `json:"version"`
	Date      string     `json:"date,omitempty"`
	Notes     []string   `json:"notes"`
	Items     []NoteItem `json:"items,omitempty"`
	SourceURL string     `json:"source_url"`
}

// ReleaseNotes holds cumulative release notes across versions up to the latest version.
type ReleaseNotes struct {
	Model     string
	Version   string
	Notes     []string
	Releases  []VersionRelease
	SourceURL string
}

// Fetcher defines the contract for retrieving firmware release notes.
type Fetcher interface {
	FetchReleaseNotes(ctx context.Context, model, currentVersion, latestVersion string) (ReleaseNotes, error)
}

// Scraper fetches firmware release notes from the official ipTIME download board.
type Scraper struct {
	baseURL    string
	httpClient *http.Client
}

// NewScraper constructs a Scraper with a default HTTP client.
func NewScraper() *Scraper {
	return &Scraper{
		baseURL: BaseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type firmwareArticle struct {
	path    string
	version string
	date    string
}

// FetchReleaseNotes searches the official board for the given model and collects release notes
// for all firmware versions in (currentVersion, latestVersion] (or latestVersion only when up to date).
func (s *Scraper) FetchReleaseNotes(ctx context.Context, model, currentVersion, latestVersion string) (ReleaseNotes, error) {
	searchURL := fmt.Sprintf("%s?keyword=%s", strings.TrimRight(s.baseURL, "/"), url.QueryEscape(model))
	searchHTML, err := s.fetchHTML(ctx, searchURL)
	if err != nil {
		return ReleaseNotes{}, fmt.Errorf("공식 다운로드 목록 조회 실패: %w", err)
	}

	targets, resolvedLatest := selectTargetArticles(searchHTML, currentVersion, latestVersion)
	if len(targets) == 0 {
		return ReleaseNotes{}, fmt.Errorf("모델(%s) 버전(%s)에 해당하는 펌웨어 게시글을 찾지 못했습니다", model, resolvedLatest)
	}

	releases := make([]VersionRelease, 0, len(targets))
	flatNotes := make([]string, 0)
	for _, target := range targets {
		articleURL := resolveURL(s.baseURL, target.path)
		articleHTML, err := s.fetchHTML(ctx, articleURL)
		if err != nil {
			return ReleaseNotes{}, fmt.Errorf("릴리즈 노트 페이지(%s) 조회 실패: %w", target.version, err)
		}
		items := parseReleaseNoteItems(articleHTML, target.version)
		notes := make([]string, 0, len(items))
		for _, item := range items {
			notes = append(notes, item.Text)
		}
		releases = append(releases, VersionRelease{
			Version:   target.version,
			Date:      target.date,
			Notes:     notes,
			Items:     items,
			SourceURL: articleURL,
		})
		for _, n := range notes {
			flatNotes = append(flatNotes, fmt.Sprintf("[%s] %s", target.version, n))
		}
	}

	if resolvedLatest == "" {
		resolvedLatest = currentVersion
	}

	return ReleaseNotes{
		Model:     model,
		Version:   resolvedLatest,
		Notes:     flatNotes,
		Releases:  releases,
		SourceURL: releases[0].SourceURL,
	}, nil
}

func (s *Scraper) fetchHTML(ctx context.Context, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "iptime-fw-checker/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func selectTargetArticles(searchHTML, currentVersion, latestVersion string) ([]firmwareArticle, string) {
	matches := articleEntryRe.FindAllStringSubmatch(searchHTML, -1)
	articles := make([]firmwareArticle, 0, len(matches))
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		path := m[1]
		inner := m[2]
		titleMatch := rowTitleRe.FindStringSubmatch(inner)
		if len(titleMatch) < 2 {
			continue
		}
		title := html.UnescapeString(strings.TrimSpace(titleMatch[1]))
		if !strings.Contains(title, "[펌웨어]") {
			continue
		}
		ver := titleVersionRe.FindString(title)
		date := ""
		if dateMatch := rowDateRe.FindStringSubmatch(inner); len(dateMatch) >= 2 {
			date = strings.TrimSpace(dateMatch[1])
		}
		articles = append(articles, firmwareArticle{
			path:    path,
			version: ver,
			date:    date,
		})
	}

	if len(articles) == 0 {
		return nil, latestVersion
	}

	resolvedLatest := strings.TrimSpace(latestVersion)
	if resolvedLatest == "" {
		for _, a := range articles {
			if a.version == "" {
				continue
			}
			if resolvedLatest == "" || compareVersions(a.version, resolvedLatest) > 0 {
				resolvedLatest = a.version
			}
		}
	}

	// If an update is available (latest > current), collect all versions in (current, latest].
	if currentVersion != "" && resolvedLatest != "" && compareVersions(resolvedLatest, currentVersion) > 0 {
		var cumulative []firmwareArticle
		for _, a := range articles {
			if a.version == "" {
				continue
			}
			if compareVersions(a.version, currentVersion) > 0 && compareVersions(a.version, resolvedLatest) <= 0 {
				cumulative = append(cumulative, a)
			}
		}
		if len(cumulative) > 0 {
			return cumulative, resolvedLatest
		}
	}

	// Fallback / up-to-date: return the exact resolvedLatest match, or the first firmware article.
	for _, a := range articles {
		if resolvedLatest != "" && a.version == resolvedLatest {
			return []firmwareArticle{a}, resolvedLatest
		}
	}
	return []firmwareArticle{articles[0]}, resolvedLatest
}

func parseReleaseNoteItems(articleHTML, version string) []NoteItem {
	m := proseBlockRe.FindStringSubmatch(articleHTML)
	if len(m) < 2 {
		return []NoteItem{}
	}

	tokens := tokenRe.FindAllString(m[1], -1)
	items := make([]NoteItem, 0)

	listDepth := 0
	inHeading := false
	inParagraph := false
	liStack := make([]int, 0)
	var buf strings.Builder

	flush := func(kind string, level int) {
		raw := buf.String()
		buf.Reset()

		rawLines := strings.Split(raw, "\n")
		cleanedLines := make([]string, 0, len(rawLines))
		for _, line := range rawLines {
			c := strings.TrimSpace(multiSpaceRe.ReplaceAllString(html.UnescapeString(line), " "))
			if c != "" {
				cleanedLines = append(cleanedLines, c)
			}
		}
		if len(cleanedLines) == 0 {
			return
		}
		text := strings.Join(cleanedLines, "\n")
		if version != "" && (text == "펌웨어 "+version || text == version) {
			return
		}
		items = append(items, NoteItem{
			Kind:  kind,
			Level: level,
			Text:  text,
		})
	}

	for _, tok := range tokens {
		if strings.HasPrefix(tok, "<") {
			tag := strings.ToLower(strings.TrimSpace(tok))
			switch {
			case strings.HasPrefix(tag, "<h1") || strings.HasPrefix(tag, "<h2") || strings.HasPrefix(tag, "<h3"):
				buf.Reset()
				inHeading = true
			case strings.HasPrefix(tag, "</h1") || strings.HasPrefix(tag, "</h2") || strings.HasPrefix(tag, "</h3"):
				if inHeading {
					flush("heading", 0)
					inHeading = false
				}
			case strings.HasPrefix(tag, "<p"):
				if len(liStack) == 0 {
					buf.Reset()
					inParagraph = true
				}
			case strings.HasPrefix(tag, "</p"):
				if inParagraph {
					flush("paragraph", 0)
					inParagraph = false
				}
			case strings.HasPrefix(tag, "<ul") || strings.HasPrefix(tag, "<ol"):
				if len(liStack) > 0 && strings.TrimSpace(buf.String()) != "" {
					flush("bullet", liStack[len(liStack)-1])
				}
				listDepth++
			case strings.HasPrefix(tag, "</ul") || strings.HasPrefix(tag, "</ol"):
				if listDepth > 0 {
					listDepth--
				}
			case strings.HasPrefix(tag, "<li"):
				if len(liStack) > 0 && strings.TrimSpace(buf.String()) != "" {
					flush("bullet", liStack[len(liStack)-1])
				}
				level := listDepth
				if level == 0 {
					level = 1
				}
				liStack = append(liStack, level)
				buf.Reset()
			case strings.HasPrefix(tag, "</li"):
				if len(liStack) > 0 {
					level := liStack[len(liStack)-1]
					liStack = liStack[:len(liStack)-1]
					flush("bullet", level)
				}
			case strings.HasPrefix(tag, "<br"):
				buf.WriteByte('\n')
			}
			continue
		}

		if inHeading || inParagraph || len(liStack) > 0 {
			buf.WriteString(tok)
		}
	}

	return items
}

func compareVersions(a, b string) int {
	ap, aOk := parseVersionParts(a)
	bp, bOk := parseVersionParts(b)
	if !aOk || !bOk {
		return strings.Compare(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	maxLen := len(ap)
	if len(bp) > maxLen {
		maxLen = len(bp)
	}
	for i := 0; i < maxLen; i++ {
		var av, bv int
		if i < len(ap) {
			av = ap[i]
		}
		if i < len(bp) {
			bv = bp[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

func parseVersionParts(v string) ([]int, bool) {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	if v == "" {
		return nil, false
	}
	if idx := strings.IndexAny(v, "_-"); idx >= 0 {
		v = v[:idx]
	}
	raw := strings.Split(v, ".")
	parts := make([]int, 0, len(raw))
	for _, p := range raw {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, len(parts) > 0
}

func resolveURL(base, path string) string {
	u, err := url.Parse(base)
	if err != nil {
		return path
	}
	ref, err := url.Parse(path)
	if err != nil {
		return path
	}
	return u.ResolveReference(ref).String()
}
