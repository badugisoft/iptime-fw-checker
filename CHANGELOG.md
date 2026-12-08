# Changelog

이 프로젝트의 모든 주요 변경사항은 이 파일에 기록됩니다.

형식은 [Keep a Changelog](https://keepachangelog.com/ko/1.0.0/)를 따르며, 버전 관리는 [Semantic Versioning](https://semver.org/lang/ko/)을 기준으로 합니다.

## [Unreleased]

## [v0.3.0] - 2026-12-08

### Added
- SNMP(v2c / v3 읽기 전용) 기반 공유기 모델명·현재 펌웨어 버전 조회 기능 추가 (권장 방식; 관리자 로그인 방식은 미지원 모델용 대안으로 유지)
- `ROUTER_HOST` 환경 변수 추가 (SNMP 대상 호스트 우선 사용 및 `ROUTER_URL` 미지정 시 `http://<ROUTER_HOST>` 자동 생성)
- SNMP 모드에서 공식 다운로드 게시판 게시글로부터 최신 펌웨어 버전을 자동 판별하도록 스크래퍼·서버 보완
- `README.md`, `site/index.html`, `docs/IMPLEMENTATION.md`, `.env.example`에 공유기 SNMP 설정 가이드 및 환경 변수 문서화

## [v0.2.0] - 2026-11-30

### Added
- 새 버전 발견 시 공유기 펌웨어 업데이트 페이지(`/ui/firmware`)로 바로 이동하는 버튼 추가

### Changed
- `ci.yml`을 제거하고 `v*` 태그 릴리즈 시 `.github/workflows/release.yml`에서 바이너리·GitHub Release·`ghcr.io` 컨테이너 이미지를 일괄 빌드·배포하도록 통합

## [v0.1.0] - 2026-11-28

### Added
- ipTIME 신형 관리자 UI(`/cgi/service.cgi` JSON-RPC) 기반 공유기 모델명·현재 버전·온라인 최신 버전 자동 조회
- ipTIME 공식 다운로드 게시판 누적 릴리즈 노트 수집기 (다단 인덴테이션·문단 구조 보존)
- `go:embed` 기반 단일 페이지 웹 UI (`요약 모아보기` / `전체` / 개별 버전 탭, 모델·칩셋·세대 필터링, CVE/KVE 배지 링크)
- 로컬 JSON 캐싱(`data/cache.json`) 및 강제 새로고침(`POST /api/check?force=true`) 지원
- `CHANGELOG.md` 기반 변경이력 관리 도입
- `v*` 태그 푸시 시 GitHub Release 자동 생성 및 멀티 플랫폼 바이너리(`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`) + `SHA256SUMS.txt` 빌드 워크플로우(`.github/workflows/release.yml`) 추가
- `.github/workflows/ci.yml`에서 `ghcr.io/badugisoft/iptime-fw-checker` 멀티아키텍처(`linux/amd64`, `linux/arm64`) 컨테이너 이미지 자동 빌드·푸시 지원
- 프로젝트 전용 에이전트 스킬 추가 (`.agents/skills/commit-and-push`, `.agents/skills/release`)

[Unreleased]: https://github.com/badugisoft/iptime-fw-checker/compare/v0.3.0...HEAD
[v0.3.0]: https://github.com/badugisoft/iptime-fw-checker/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/badugisoft/iptime-fw-checker/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/badugisoft/iptime-fw-checker/compare/2179b2b...v0.1.0
