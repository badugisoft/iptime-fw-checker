package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScraperFetchReleaseNotesCumulative(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/support/downloads":
			if got := r.URL.Query().Get("keyword"); got != "BE5100M" {
				t.Fatalf("keyword = %q, want BE5100M", got)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`
				<a href="/support/downloads/27927"><span class="mob-row-meta"><span>2026.11.17</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.01.2</span></a>
				<a href="/support/downloads/27833"><span class="mob-row-meta"><span>2026.11.11</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.00.8</span></a>
				<a href="/support/downloads/27618"><span class="mob-row-meta"><span>2026.10.14</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.00.4</span></a>
				<a href="/support/downloads/27563"><span class="mob-row-meta"><span>2026.10.12</span></span><span class="mob-row-title">[사용설명서] ipTIME BE5100M 사용설명서</span></a>
			`))
		case "/support/downloads/27927":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`
				<div class="prose-md">
					<h1>펌웨어 16.01.2</h1>
					<ul><li>무선 안정성 향상</li></ul>
				</div></div>
			`))
		case "/support/downloads/27833":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`
				<div class="prose-md">
					<h1>펌웨어 16.00.8</h1>
					<ul><li>EasyMesh 연결 개선</li></ul>
				</div></div>
			`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	s := &Scraper{
		baseURL:    ts.URL + "/support/downloads",
		httpClient: ts.Client(),
	}

	res, err := s.FetchReleaseNotes(context.Background(), "BE5100M", "16.00.4", "16.01.2")
	if err != nil {
		t.Fatalf("FetchReleaseNotes() error: %v", err)
	}
	if len(res.Releases) != 2 {
		t.Fatalf("len(Releases) = %d, want 2 (%+v)", len(res.Releases), res.Releases)
	}
	if res.Releases[0].Version != "16.01.2" || res.Releases[0].Date != "2026.11.17" {
		t.Errorf("Releases[0] = %+v, want 16.01.2 (2026.11.17)", res.Releases[0])
	}
	if res.Releases[1].Version != "16.00.8" || res.Releases[1].Date != "2026.11.11" {
		t.Errorf("Releases[1] = %+v, want 16.00.8 (2026.11.11)", res.Releases[1])
	}
	if res.SourceURL != ts.URL+"/support/downloads/27927" {
		t.Fatalf("SourceURL = %q, want %s/support/downloads/27927", res.SourceURL, ts.URL)
	}
}

func TestScraperResolvesLatestVersionWhenEmpty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/support/downloads":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`
				<a href="/support/downloads/27927"><span class="mob-row-meta"><span>2026.11.17</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.01.2</span></a>
				<a href="/support/downloads/27833"><span class="mob-row-meta"><span>2026.11.11</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.00.8</span></a>
				<a href="/support/downloads/27618"><span class="mob-row-meta"><span>2026.10.14</span></span><span class="mob-row-title">[펌웨어] ipTIME 공유기 펌웨어 16.00.4</span></a>
			`))
		case "/support/downloads/27927":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<div class="prose-md"><h1>펌웨어 16.01.2</h1><ul><li>무선 안정성 향상</li></ul></div></div>`))
		case "/support/downloads/27833":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<div class="prose-md"><h1>펌웨어 16.00.8</h1><ul><li>EasyMesh 연결 개선</li></ul></div></div>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	s := &Scraper{
		baseURL:    ts.URL + "/support/downloads",
		httpClient: ts.Client(),
	}

	// Update available case: latestVersion == ""
	res, err := s.FetchReleaseNotes(context.Background(), "BE5100M", "16.00.4", "")
	if err != nil {
		t.Fatalf("FetchReleaseNotes(empty latest) error: %v", err)
	}
	if res.Version != "16.01.2" {
		t.Fatalf("res.Version = %q, want 16.01.2", res.Version)
	}
	if len(res.Releases) != 2 {
		t.Fatalf("len(res.Releases) = %d, want 2", len(res.Releases))
	}

	// Up-to-date case: currentVersion == 16.01.2, latestVersion == ""
	resUpToDate, err := s.FetchReleaseNotes(context.Background(), "BE5100M", "16.01.2", "")
	if err != nil {
		t.Fatalf("FetchReleaseNotes(up-to-date) error: %v", err)
	}
	if resUpToDate.Version != "16.01.2" || len(resUpToDate.Releases) != 1 {
		t.Fatalf("unexpected up-to-date result: %+v", resUpToDate)
	}
}

func TestParseReleaseNoteItemsIndentation(t *testing.T) {
	rawHTML := `<div class="prose-md">
		<h1>펌웨어 16.00.6</h1>
		<h2>1. DNS 보안 기능 추가</h2>
		<p><small><b>[DNS 보안]</b></small> 메뉴가 추가되었습니다.<br/>
		내부 기기의 DNS 요청을 모읍니다.</p>
		<ul>
			<li><strong>DNS 리다이렉트</strong>
				<ul>
					<li>지정한 DNS 서버로 전달합니다.</li>
					<li>모든 기기에 적용할 수 있습니다.</li>
				</ul>
			</li>
			<li>펌웨어 저장 공간이 8MB 이하인 제품에서는 지원하지 않습니다.</li>
		</ul>
	</div></div>`

	items := parseReleaseNoteItems(rawHTML, "16.00.6")
	if len(items) != 6 {
		t.Fatalf("len(items) = %d, want 6: %+v", len(items), items)
	}
	if items[0].Kind != "heading" || items[0].Text != "1. DNS 보안 기능 추가" {
		t.Errorf("items[0] = %+v", items[0])
	}
	if items[1].Kind != "paragraph" {
		t.Errorf("items[1].Kind = %q, want paragraph", items[1].Kind)
	}
	if items[2].Kind != "bullet" || items[2].Level != 1 || items[2].Text != "DNS 리다이렉트" {
		t.Errorf("items[2] = %+v", items[2])
	}
	if items[3].Kind != "bullet" || items[3].Level != 2 {
		t.Errorf("items[3] = %+v, want level 2 bullet", items[3])
	}
	if items[4].Kind != "bullet" || items[4].Level != 2 {
		t.Errorf("items[4] = %+v, want level 2 bullet", items[4])
	}
	if items[5].Kind != "bullet" || items[5].Level != 1 {
		t.Errorf("items[5] = %+v, want level 1 bullet", items[5])
	}
}
