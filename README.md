# ipTIME Firmware Checker

[![Release](https://img.shields.io/github/v/release/badugisoft/iptime-fw-checker?sort=semver)](https://github.com/badugisoft/iptime-fw-checker/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/badugisoft/iptime-fw-checker)](./go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![GHCR](https://img.shields.io/badge/ghcr.io-iptime--fw--checker-2496ED?logo=docker&logoColor=white)](https://github.com/badugisoft/iptime-fw-checker/pkgs/container/iptime-fw-checker)
[![GitHub Pages](https://img.shields.io/badge/Project%20Page-GitHub%20Pages-38bdf8)](https://badugisoft.github.io/iptime-fw-checker/)

로컬 ipTIME 공유기의 모델명과 현재·최신 펌웨어 버전을 자동 조회하고, **현재 버전부터 최신 버전까지의 누적 업데이트 내역(릴리즈 노트)과 보안 패치(CVE/KVE)**를 단일 페이지 웹 UI에서 한눈에 확인할 수 있는 Go 기반 도구입니다.

> 🌐 **프로젝트 안내 페이지:** https://badugisoft.github.io/iptime-fw-checker/

## 스크린샷

![ipTIME Firmware Checker 웹 UI](./docs/images/screenshot-main.png)

## 왜 필요한가요?

ipTIME 공유기 관리자 화면에서는 **"새 펌웨어 있음"** 여부만 표시될 뿐, 내 공유기 버전과 최신 버전 사이에 어떤 기능 개선·버그 수정·보안 패치가 누적되었는지 확인하려면 공식 다운로드 게시판을 일일이 찾아봐야 합니다.  
`iptime-fw-checker`는 이 과정을 자동화해, **내 공유기 모델과 칩셋 세대에 해당하는 변경사항만** 깔끔하게 모아 보여줍니다.

## 주요 기능

- **공유기 자동 조회:** **SNMP(v2c/v3 읽기 전용, 권장)** 또는 신형 ipTIME 관리자 UI(`/cgi/service.cgi` JSON-RPC)에 접속해 모델명·현재 버전·최신 버전을 조회
- **버전별 누적 릴리즈 노트:** ipTIME 공식 다운로드 게시판에서 현재 버전 초과 ~ 최신 버전 이하 구간의 모든 펌웨어 게시글을 수집하고, 원본 HTML의 다단 인덴테이션·문단 구조를 보존해 표시
- **요약 모아보기 & 버전 탭:** `요약 모아보기` / `전체` / 개별 버전 탭 전환 지원, 주제별 통합 카드 및 누적 보안 패치(`CVE` / `KVE`) 건수 요약
- **모델 · 칩셋 · 세대 필터링:** 릴리즈 노트의 `대상 제품` / `지원 제품` 및 칩셋·세대(`AC`, `BE`, `AX`)를 자동 추론해 현재 공유기와 무관한 모델/칩셋 항목은 흐리게 표시 (`[DNS 보안]` 등 메뉴/기능 태그는 예외 처리)
- **보안 취약점 링크:** `CVE`(cve.org) 및 `KVE`(검색) 배지 링크 자동 생성
- **로컬 JSON 캐싱:** 조회 결과를 `data/cache.json`에 저장해 동일 버전 재요청 시 크롤링 생략 (`강제 새로고침` 지원)
- **단일 바이너리 & 컨테이너 배포:** `go:embed`로 웹 UI를 바이너리에 내장하며 CGO 없이 단일 바이너리로 빌드 가능

## 지원 대상 및 주의사항

- **조회 방식 (권장 → 대안):**
  - **SNMP (권장):** 공유기 관리 화면에서 SNMP(v2c 또는 v3, **읽기 전용**)를 켜면 관리자 비밀번호 없이 모델명·현재 펌웨어 버전을 조회합니다. (`ROUTER_SNMP_COMMUNITY` 또는 `ROUTER_SNMP_USER` 설정 시 자동 선택)
  - **관리자 로그인 (대안):** SNMP를 지원하지 않는 모델에서는 신형 ipTIME Flutter Web UI(`/cgi/service.cgi` JSON-RPC) 로그인 방식을 사용합니다.
- **네트워크 및 보안:** 로컬 홈 네트워크 전용 도구로 설계되었습니다. `.env` 파일에는 SNMP 커뮤니티/계정이나 공유기 관리자 비밀번호가 포함될 수 있으므로 외부에 노출하거나 Git에 커밋하지 마세요.

## 공유기 SNMP 설정 방법 (권장)

관리자 비밀번호를 입력하지 않고 **읽기 전용**으로 모델명과 현재 펌웨어 버전만 안전하게 조회할 수 있습니다.

1. ipTIME 공유기 관리자 페이지에 접속해 **SNMP 설정** 메뉴로 이동합니다. (보통 `고급 설정` → `특수기능` 또는 `시스템 관리` → `SNMP 설정`)
2. **SNMP 실행**을 **켜짐**으로 변경하고, 포트번호는 기본 `161`을 유지합니다.
3. **SNMP 버전**을 선택합니다.
   - `V2C` (간편, 내부망 권장): **Community1 | 읽기전용**만 **사용함**으로 선택하고 이름(예: `fw-checker`)을 입력합니다.
   - `V3` (보안 강화): 사용자 이름과 인증(`SHA` 등)·암호화(`AES` 등) 비밀번호를 설정합니다.
4. **Community2 | 읽기쓰기**와 **SNMP Trap**은 **사용안함**으로 두는 것을 권장합니다.
5. **적용**을 누른 뒤, `.env` 또는 실행 환경 변수에 `ROUTER_HOST`와 `ROUTER_SNMP_COMMUNITY`(v2c) 또는 `ROUTER_SNMP_USER` 등(v3)을 입력합니다.

> SNMP를 지원하지 않는 구형/보급형 모델에서는 SNMP 변수를 비워 두고 `ROUTER_USER`, `ROUTER_PASSWORD`를 입력하면 기존 관리자 로그인 방식으로 자동 동작합니다.

## 빠른 시작

### Homebrew로 설치 및 실행 (macOS / Linux)

1. 탭(Tap)을 등록하고 설치:
   ```bash
   brew tap badugisoft/tap
   brew install iptime-fw-checker
   ```

2. 또는 경로를 지정해 한 번에 설치:
   ```bash
   brew install badugisoft/tap/iptime-fw-checker
   ```

3. 실행 (현재 디렉터리의 `.env`를 읽거나 환경 변수를 직접 지정, 로컬 실행 시 `CACHE_PATH` 지정 권장):
   ```bash
   # SNMP v2c (권장 — ROUTER_HOST만 지정하면 ROUTER_URL은 http://<ROUTER_HOST>로 자동 생성)
   ROUTER_HOST=192.168.0.1 ROUTER_SNMP_COMMUNITY=fw-checker CACHE_PATH=./cache.json iptime-fw-checker

   # 또는 SNMP 미지원 모델용 관리자 로그인 (대안)
   ROUTER_HOST=192.168.0.1 ROUTER_USER=admin ROUTER_PASSWORD=your_password CACHE_PATH=./cache.json iptime-fw-checker
   ```

### 소스에서 직접 실행 (Go 1.24+)

1. 환경 변수 파일 준비:
   ```bash
   cp .env.example .env
   # .env 파일에 공유기 IP(ROUTER_HOST)와 SNMP 설정(ROUTER_SNMP_COMMUNITY 또는 v3 계정) 입력
   # (SNMP 미지원 모델은 ROUTER_USER, ROUTER_PASSWORD 입력)
   ```

2. 실행:
   ```bash
   make run
   # 또는
   CACHE_PATH=./data/cache.json go run ./cmd/server
   ```

### Docker / Docker Compose로 실행

```bash
# GitHub Container Registry 사전 빌드 이미지 사용 (linux/amd64, linux/arm64)
docker run -d --name iptime-fw-checker \
  -p 8765:8765 \
  --env-file .env \
  -v "$(pwd)/data:/app/data" \
  ghcr.io/badugisoft/iptime-fw-checker:latest

# 또는 로컬 소스로 직접 빌드해 실행
docker compose up --build
```

### 웹 UI 접속

- `http://localhost:8765` (기본 `PORT=8765`)

## 환경 변수

| 변수 | 기본값 | 설명 |
| :--- | :--- | :--- |
| `ROUTER_HOST` | _(빈 문자열)_ | 공유기 IP 또는 호스트명 (SNMP 대상 호스트로 우선 사용; `ROUTER_URL` 미지정 시 `http://<ROUTER_HOST>` 자동 생성) |
| `ROUTER_URL` | `http://192.168.0.1` | 공유기 웹 관리자 URL (`ROUTER_HOST`만 설정하면 자동 생성되며, HTTPS·비표준 포트 사용 시 별도 지정) |
| `ROUTER_SNMP_COMMUNITY` | _(빈 문자열)_ | **[권장]** SNMP v2c 읽기 전용 커뮤니티 이름 (설정 시 SNMP 모드 활성화) |
| `ROUTER_SNMP_PORT` | `161` | SNMP UDP 포트 |
| `ROUTER_SNMP_VERSION` | _(자동)_ | SNMP 버전 (`2c` 또는 `3`; 미지정 시 `ROUTER_SNMP_USER` 유무로 자동 판별) |
| `ROUTER_SNMP_USER` | _(빈 문자열)_ | **[권장/보안]** SNMP v3 사용자 이름 (설정 시 SNMP v3 모드 활성화) |
| `ROUTER_SNMP_AUTH_PROTOCOL` | _(자동/`sha`)_ | SNMP v3 인증 프로토콜 (`noauth`, `md5`, `sha`, `sha224`, `sha256`, `sha384`, `sha512`) |
| `ROUTER_SNMP_AUTH_PASSWORD` | _(빈 문자열)_ | SNMP v3 인증 비밀번호 |
| `ROUTER_SNMP_PRIV_PROTOCOL` | _(자동/`aes`)_ | SNMP v3 암호화 프로토콜 (`nopriv`, `des`, `aes`, `aes192`, `aes256`) |
| `ROUTER_SNMP_PRIV_PASSWORD` | _(빈 문자열)_ | SNMP v3 암호화 비밀번호 |
| `ROUTER_USER` | `admin` | **[대안]** SNMP 미지원 모델용 공유기 관리자 아이디 |
| `ROUTER_PASSWORD` | _(빈 문자열)_ | **[대안]** SNMP 미지원 모델용 공유기 관리자 비밀번호 |
| `CACHE_PATH` | `/app/data/cache.json` | 로컬 JSON 캐시 파일 경로 (로컬 실행 시 `./data/cache.json` 권장) |
| `PORT` | `8765` | HTTP 서버 수신 포트 |

## API 명세

| Method | Path | 설명 |
| :--- | :--- | :--- |
| `GET` | `/` | 단일 페이지 웹 UI (`web/static/index.html`) 반환 |
| `GET` | `/api/health` | 서버 헬스체크 (`{"status":"ok"}`) |
| `GET` | `/api/cache` | 마지막으로 캐시된 조회 결과 반환 |
| `POST` | `/api/check` | 공유기 조회 → 버전 비교 → (필요 시) 누적 릴리즈 노트 수집 (`?force=true` 지원) |

## 프로젝트 구조

```text
iptime-fw-checker/
├── .agents/skills/              # 프로젝트 전용 커밋·푸시 및 릴리즈 스킬
├── .github/
│   ├── ISSUE_TEMPLATE/          # 버그 제보 및 공유기 지원 요청 템플릿
│   └── workflows/
│       ├── pages.yml            # GitHub Pages 자동 빌드 및 배포
│       └── release.yml          # v* 태그 기반 GitHub Release, 바이너리, Homebrew Tap 및 GHCR 컨테이너 빌드
├── cmd/server/main.go           # 서버 진입점 및 graceful shutdown
├── internal/
│   ├── cache/                   # 로컬 JSON 파일 캐시 (Store)
│   ├── config/                  # 환경변수 및 .env 설정 로드
│   ├── router/                  # ipTIME 공유기 JSON-RPC 클라이언트
│   ├── scraper/                 # ipTIME 공식 다운로드 게시판 누적 크롤러
│   └── server/                  # net/http API 라우터 및 버전 비교
├── web/
│   ├── embed.go                 # 정적 UI 바이너리 임베드
│   └── static/index.html        # 단일 페이지 웹 UI (SPA)
├── site/
│   └── index.html               # GitHub Pages 홍보/안내 랜딩 페이지
├── data/                        # 로컬 캐시 볼륨 마운트 경로
├── docs/
│   ├── images/                  # README 및 GitHub Pages용 스크린샷
│   └── IMPLEMENTATION.md        # 상세 구현 설계 문서
├── CHANGELOG.md                 # 버전별 변경이력 (Keep a Changelog)
├── CONTRIBUTING.md
├── LICENSE                      # MIT License
├── Makefile
├── Dockerfile
├── docker-compose.yml
├── .env.example
└── go.mod
```

## 문서 및 기여

- 상세 구현 설계: [docs/IMPLEMENTATION.md](./docs/IMPLEMENTATION.md)
- 기여 가이드: [CONTRIBUTING.md](./CONTRIBUTING.md)
- 라이선스: [LICENSE](./LICENSE) (MIT)
