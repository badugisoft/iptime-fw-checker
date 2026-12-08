# 구현 설계 문서 (Implementation Guide)

## 1. 목표 및 요구사항

- **단일 페이지 웹사이트(SPA):** 별도 프론트엔드 빌드 파이프라인 없이 Go `embed`와 `net/http`로 정적 HTML/CSS/JS를 직접 서빙
- **경량 Go 백엔드:** CGO 없는 순수 Go(`net/http`, `github.com/gosnmp/gosnmp`) 기반으로 단일 바이너리 빌드 가능
- **컨테이너 배포:** 멀티스테이지 `Dockerfile` + `docker-compose.yml`로 로컬 PC 또는 홈서버/NAS에서 경량 실행 가능
- **On-demand 확인:** 주기적 백그라운드 실행이나 외부 알림 없이 사용자가 웹 화면에서 확인 버튼을 클릭할 때만 동작
- **공유기 정보 자동 조회:**
  - **SNMP (v2c / v3 읽기 전용, 권장):** 관리자 비밀번호 없이 공유기 모델명과 현재 펌웨어 버전을 조회 (최신 버전은 공식 다운로드 게시판에서 자동 판별)
  - **관리자 UI RPC (대안):** SNMP 미지원 모델에서는 공유기 내부 관리자 UI에서 **모델명**, **현재 펌웨어 버전**, **온라인 최신 버전**을 조회
- **버전 비교 및 캐싱:**
  - `server.IsNewerVersion`으로 현재 버전과 최신 버전을 비교
  - 동일한 `model + current_version + latest_version`을 다시 조회할 경우 공식 사이트 재크롤링 없이 로컬 캐시(`data/cache.json`)에서 결과 반환
- **누적 업데이트 내역 조회:** 현재 버전 초과 ~ 최신 버전 이하 구간의 모든 펌웨어 게시글을 수집하고, 원본 HTML의 문단·다단 인덴테이션 구조를 보존해 표시

---

## 2. 아키텍처 개요

```text
[Browser (SPA)]
   │  GET /                 -> 단일 페이지 UI 로드 (embed)
   │  POST /api/check       -> 펌웨어 확인 트리거 (?force=true 지원)
   ▼
[Go HTTP Server (net/http)]
   ├─ 1. router.Fetcher     -> router.SNMPClient (SNMP v2c/v3, 권장) 또는 router.Client (/cgi/service.cgi, 대안)
   ├─ 2. cache.Store        -> data/cache.json 확인 (동일 모델·버전 쌍 캐시 히트 시 반환)
   └─ 3. scraper.Scraper    -> ipTIME 공식 사이트(/support/downloads)에서 누적 릴리즈 노트 파싱
```

---

## 3. 모듈별 상세 구현

### 3.1 `internal/router/` (공유기 통신)

#### A. `snmp.go` (`SNMPClient`, 권장)
- `ROUTER_SNMP_COMMUNITY` 또는 `ROUTER_SNMP_USER`가 설정되면 자동 활성화됩니다.
- 대상 호스트는 `ROUTER_HOST`를 우선 사용하며, 미지정 시 `ROUTER_URL`의 호스트를 추출합니다. (`ROUTER_URL`이 비어 있으면 `http://<ROUTER_HOST>`를 자동 생성)
- ipTIME 엔터프라이즈 OID(`.1.3.6.1.4.1.12874.1.1.2.0` 모델명, `.1.3.6.1.4.1.12874.1.1.3.0` 펌웨어 버전)를 `SNMP GET`으로 조회해 `ipTIME ` 접두사 제거 및 버전 정규화(`normalizeIPTimeVersion`)를 수행합니다.
- SNMPv2c(커뮤니티 문자열) 및 SNMPv3(USM `auth`/`priv`)을 모두 지원하며, `LatestVersion`은 빈 문자열로 반환해 스크래퍼가 공식 게시판에서 최신 버전을 판별하도록 합니다.

#### B. `client.go` (`Client`, 대안)
신형 ipTIME Flutter Web UI(`/ui/`) 기반 펌웨어의 API 흐름을 구현합니다.

1. **모델명 조회**
   - `GET /` 응답 HTML의 `window.env = { PRODUCT: "..." }`에서 모델명 추출 후 대문자 정규화 (예: `be5100m` → `BE5100M`)
2. **세션 로그인 (`POST /cgi/service.cgi`)**
   - 필수 헤더: `Content-Type: application/json; charset=utf-8`, `Referer: {baseURL}/ui/`
   - 요청 본문: `{"method":"session/login","params":{"id":"...","pw":"..."}}`
   - `net/http/cookiejar`를 통해 세션 쿠키 자동 유지, 조회 완료 후 `session/logout` 호출
3. **현재 버전 및 온라인 최신 버전 조회**
   - `{"method":"firmware/info"}` → `result.version` (예: `"16.004"`)
   - `{"method":"firmware/version/latest"}` → `result` (예: `"16.012"`)
4. **버전 문자열 정규화 (`normalizeIPTimeVersion`)**
   - RPC의 압축 버전 표기(`16.004`, `16.012`)를 공식 사이트 표기(`16.00.4`, `16.01.2`)로 변환

### 3.2 `internal/scraper/scraper.go` (공식 사이트 누적 릴리즈 노트 수집)

- **검색 URL:** `https://iptime.com/support/downloads?keyword=<model>`
- **수집 전략:**
  1. 검색 결과의 `<a href="/support/downloads/<id>">` 항목에서 `[펌웨어]` 제목, 버전, 등록일 추출
  2. 업데이트가 있는 경우 `currentVersion < version <= latestVersion` 범위의 모든 게시글을 최신순으로 선택 (최신 상태면 `latestVersion` 1건 선택; SNMP 모드처럼 `latestVersion`이 비어 있으면 게시글 중 최고 버전을 최신 버전으로 자동 판별)
  3. 각 게시글의 `<div class="prose-md">` 내부 HTML을 토큰 단위로 파싱(`parseReleaseNoteItems`)하여 `NoteItem`(`kind`: `heading`/`paragraph`/`bullet`, `level`: 중첩 깊이, `text`)과 하위 호환 `Notes []string` 생성

### 3.3 `internal/cache/cache.go` (로컬 캐시)

- **저장 경로:** `CACHE_PATH` 환경변수 (Docker 기본 `/app/data/cache.json`, 로컬 실행 시 `./data/cache.json` 권장)
- **캐시 키:** `model`, `current_version`, `latest_version`이 모두 일치할 때만 캐시 히트 (`?force=true`로 무시 가능)
- **저장 구조:** `releases` 배열에 버전별 `VersionRelease`(`version`, `date`, `notes`, `items`, `source_url`) 저장

### 3.4 `web/static/index.html` (단일 페이지 웹 UI)

- **탭 전환:** `요약 모아보기` / `전체 (N)` / 개별 버전(`v16.01.2` 등) 탭 지원
- **요약 모아보기:** 누적 버전 수, 현재 공유기 관련 변경 건수, 누적 보안 패치(`CVE` · `KVE`) 집계 및 주제별 통합 카드 제공 (`다른 모델 전용 항목도 함께 보기` 토글 포함)
- **모델 · 칩셋 · 세대 판별:** `대상 제품`/`지원 제품` 목록과 칩셋·세대(`AC`, `BE`, `AX`)를 자동 추론해 비대상 항목만 흐리게 표시하고, `[DNS 보안]` 등 메뉴/기능 태그는 원문 그대로 유지
- **보안 링크:** `CVE`는 `https://www.cve.org/CVERecord?id=...`, `KVE`는 검색 링크로 연결

---

## 4. 컨테이너 및 네트워크 고려사항

- **로컬 공유기 접근:** Docker 컨테이너 내부에서 호스트의 로컬 네트워크(`192.168.0.1` 등)로 통신해야 합니다.
  - macOS Docker Desktop에서는 브리지 네트워크에서도 사설 IP 아웃바운드 라우팅이 동작하며, Linux 환경에서 필요 시 `network_mode: host`를 고려할 수 있습니다.
- **포트:** 컨테이너 내부 `8765` 포트를 호스트 `8765` 포트로 매핑 (`http://localhost:8765`).

---

## 5. 구현 현황 및 향후 확장

- [x] SNMP (v2c / v3 읽기 전용) 공유기 모델·버전 조회 및 공식 게시판 최신 버전 자동 판별 구현
- [x] 신형 ipTIME 공유기 관리자 UI(`/cgi/service.cgi`) 로그인·버전확인·온라인체크 구현
- [x] `https://iptime.com/support/downloads` 검색 및 누적 릴리즈 노트·인덴테이션 파싱 구현
- [x] `요약 모아보기` / 버전별 탭 / 칩셋·세대 필터링 / CVE·KVE 링크 UI 구현
- [ ] 구형 ipTIME HTML CGI (`/sess-bin/login_handler.cgi`, `/cgi-bin/timepro.cgi`) 폴백 지원
- [ ] 로그인 Captcha 활성화 환경에 대한 UI 프록시 또는 수동 모델 지정 폴백
