# Contributing to ipTIME Firmware Checker

기여에 관심을 가져 주셔서 감사합니다! 버그 제보, 공유기 모델/펌웨어 호환성 개선, UI 개선 등 모든 형태의 기여를 환영합니다.

## 개발 환경 준비

- Go 1.24 이상
- Docker / Docker Compose (컨테이너 테스트 시)

```bash
cp .env.example .env
# .env 파일에 테스트할 공유기 주소와 계정 입력 (절대 커밋하지 마세요)
```

## 로컬 실행 및 테스트

```bash
# 단위 테스트
go test -v ./...

# 정적 분석 및 빌드
go vet ./...
go build ./...

# 로컬 서버 실행 (기본 포트 8765)
CACHE_PATH=./data/cache.json go run ./cmd/server
```

## Pull Request 가이드

1. 이슈를 먼저 등록하거나 기존 이슈에 작업 의사를 남겨 주세요.
2. 기능 추가/버그 수정 시 관련 단위 테스트(`*_test.go`)를 함께 작성해 주세요.
3. PR 전 `go test ./...`, `go vet ./...`, `gofmt -l .`를 확인해 주세요.
4. `.env` 파일, 공유기 비밀번호, MAC 주소, 내부 네트워크 IP 등 개인/보안 정보가 포함되지 않았는지 반드시 확인해 주세요.

## 지원하지 않는 공유기 펌웨어 제보

현재 기본 구현은 신형 ipTIME Flutter UI(`/cgi/service.cgi` JSON-RPC)를 대상으로 합니다.
구형 CGI(`/sess-bin/login_handler.cgi`, `/cgi-bin/timepro.cgi`) 공유기 지원을 원하시는 경우, `Router / Firmware Support` 이슈 템플릿에 모델명과 펌웨어 버전을 남겨 주세요.
