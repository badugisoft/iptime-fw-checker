---
name: commit-and-push
description: >-
  iptime-fw-checker 저장소에서 코드 검증, 민감 파일 점검, CHANGELOG 확인을 거쳐
  안전하게 Git 커밋과 푸시를 수행할 때 사용합니다.
---

# Commit and Push Skill

이 스킬은 변경사항을 점검하고 테스트한 뒤, 사용자 승인을 받아 커밋 및 원격 저장소(`origin/main`) 푸시를 진행하는 표준 절차입니다.

## 실행 절차

1. **원격 저장소 최신화 및 상태 확인**
   - `git fetch && git status -sb`로 로컬 브랜치가 원격보다 뒤처져 있지 않은지 확인합니다.
   - 뒤처져 있다면 `git pull --rebase` 등으로 먼저 동기화합니다.

2. **변경 내역 및 민감 파일 점검**
   - `git diff` 및 `git status --short`로 변경된 파일과 untracked 파일을 확인합니다.
   - `.env`, `data/*.json` 등 개인 공유기 정보나 캐시 파일이 스테이징 대상에 포함되지 않았는지 반드시 확인합니다.

3. **코드 포맷 · 정적 검사 · 테스트 실행**
   - 아래 명령으로 모든 검증이 통과하는지 확인합니다:
     ```bash
     gofmt -l .
     go vet ./...
     go test ./...
     ```
   - `gofmt -l .` 출력이 비어 있지 않으면 `gofmt -w .`로 포맷을 맞춥니다.

4. **CHANGELOG 확인**
   - 기능 추가, 버그 수정, 주요 설정 변경이 포함된 경우 `CHANGELOG.md`의 `## [Unreleased]` 섹션에 요약이 반영되어 있는지 확인합니다.
   - 누락되어 있다면 사용자에게 `CHANGELOG.md` 업데이트 여부를 확인하거나 반영합니다.

5. **사용자 승인 요청 후 커밋 및 푸시**
   - 커밋할 파일 목록과 제안할 커밋 메시지를 사용자에게 명확히 보여주고 **승인을 받은 뒤** 실행합니다.
   - 승인 후:
     ```bash
     git add <files>
     git commit -m "<commit message>"
     git push origin main
     ```
   - 푸시 후 `git status -sb` 및 최신 커밋 해시를 보고합니다.
