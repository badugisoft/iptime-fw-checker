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

- **공유기 자동 조회:** 신형 ipTIME 관리자 UI(`/cgi/service.cgi` JSON-RPC)에 접속해 모델명·현재 버전·온라인 최신 버전을 조회
- **버전별 누적 릴리즈 노트:** ipTIME 공식 다운로드 게시판에서 현재 버전 초과 ~ 최신 버전 이하 구간의 모든 펌웨어 게시글을 수집하고, 원본 HTML의 다단 인덴테이션·문단 구조를 보존해 표시
- **요약 모아보기 & 버전 탭:** `요약 모아보기` / `전체` / 개별 버전 탭 전환 지원, 주제별 통합 카드 및 누적 보안 패치(`CVE` / `KVE`) 건수 요약
- **모델 · 칩셋 · 세대 필터링:** 릴리즈 노트의 `대상 제품` / `지원 제품` 및 칩셋·세대(`AC`, `BE`, `AX`)를 자동 추론해 현재 공유기와 무관한 모델/칩셋 항목은 흐리게 표시 (`[DNS 보안]` 등 메뉴/기능 태그는 예외 처리)
- **보안 취약점 링크:** `CVE`(cve.org) 및 `KVE`(검색) 배지 링크 자동 생성
- **로컬 JSON 캐싱:** 조회 결과를 `data/cache.json`에 저장해 동일 버전 재요청 시 크롤링 생략 (`강제 새로고침` 지원)
- **단일 바이너리 & 컨테이너 배포:** `go:embed`로 웹 UI를 바이너리에 내장하며 외부 Go 의존성 없이 표준 라이브러리만으로 빌드 가능

## 지원 대상 및 주의사항

- **지원 UI:** 신형 ipTIME Flutter Web UI (`/cgi/service.cgi` JSON-RPC) 기반 펌웨어
- **네트워크 및 보안:** 로컬 홈 네트워크 전용 도구로 설계되었습니다. `.env` 파일에는 공유기 관리자 비밀번호가 포함되므로 외부에 노출하거나 Git에 커밋하지 마세요.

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
   ROUTER_URL=http://192.168.0.1 ROUTER_USER=admin ROUTER_PASSWORD=your_password CACHE_PATH=./cache.json iptime-fw-checker
   ```

### 소스에서 직접 실행 (Go 1.24+)

1. 환경 변수 파일 준비:
   ```bash
   cp .env.example .env
   # .env 파일에 공유기 주소(ROUTER_URL), 관리자 계정(ROUTER_USER, ROUTER_PASSWORD) 입력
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
| `ROUTER_URL` | `http://192.168.0.1` | 로컬 ipTIME 공유기 관리자 주소 |
| `ROUTER_USER` | `admin` | 공유기 관리자 아이디 |
| `ROUTER_PASSWORD` | _(빈 문자열)_ | 공유기 관리자 비밀번호 |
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
