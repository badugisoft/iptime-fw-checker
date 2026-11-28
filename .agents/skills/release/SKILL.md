---
name: release
description: >-
  iptime-fw-checker의 새 버전 릴리즈를 준비할 때 사용합니다. CHANGELOG.md 정리,
  버전 태그(vX.Y.Z) 생성, 푸시를 통해 GitHub Release 및 컨테이너 이미지 자동 빌드를 트리거합니다.
---

# Release Skill

이 스킬은 `CHANGELOG.md`를 기반으로 새 버전 태그(`vX.Y.Z`)를 발행하여 GitHub Actions의 자동 릴리즈(`.github/workflows/release.yml`)와 컨테이너 빌드(`.github/workflows/ci.yml`)를 트리거하는 절차입니다.

## 실행 절차

1. **저장소 및 태그 동기화**
   - `git fetch --tags && git status -sb`로 워킹 트리가 깨끗한지, `main`이 원격과 동기화되어 있는지 확인합니다.
   - 기존 태그 목록(`git tag --sort=-v:refname | head -n 10`)을 확인합니다.

2. **버전 결정 및 CHANGELOG.md 정리**
   - `CHANGELOG.md`의 `## [Unreleased]` 내용을 확인하고 Semantic Versioning(`vMAJOR.MINOR.PATCH`)에 따라 다음 버전을 제안합니다.
   - 사용자에게 릴리즈할 버전 번호(예: `v0.1.0`)를 확인받습니다.
   - `CHANGELOG.md`를 아래와 같이 정리합니다:
     - 기존 `## [Unreleased]`의 변경사항을 `## [vX.Y.Z] - YYYY-MM-DD` 섹션으로 이동합니다.
     - 상단에 빈 `## [Unreleased]` 섹션을 다시 둡니다.
     - 파일 하단의 비교 링크를 갱신합니다:
       ```markdown
       [Unreleased]: https://github.com/badugisoft/iptime-fw-checker/compare/vX.Y.Z...HEAD
       [vX.Y.Z]: https://github.com/badugisoft/iptime-fw-checker/compare/<prev_tag_or_initial_commit>...vX.Y.Z
       ```

3. **빌드 및 테스트 검증**
   - 아래 명령으로 릴리즈 전 최종 검증을 수행합니다:
     ```bash
     gofmt -l .
     go vet ./...
     go test -race ./...
     go build ./...
     ```

4. **사용자 승인 후 커밋, 태그 생성 및 푸시**
   - 변경된 `CHANGELOG.md` 커밋, 태그(`vX.Y.Z`) 생성, `main` 및 태그 푸시에 대해 사용자 승인을 받습니다.
   - 승인 후 실행:
     ```bash
     git add CHANGELOG.md
     git commit -m "chore(release): prepare vX.Y.Z"
     git tag -a vX.Y.Z -m "Release vX.Y.Z"
     git push origin main
     git push origin vX.Y.Z
     ```

5. **릴리즈 결과 확인 안내**
   - 태그가 푸시되면 GitHub Actions의 `Release` 워크플로우가 실행되어 다음 작업을 자동으로 처리합니다:
     - 테스트 검증 및 멀티 플랫폼 바이너리(`linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`) + `SHA256SUMS.txt` 빌드
     - `CHANGELOG.md` 내용과 소스코드 비교 링크가 포함된 GitHub Release 생성
     - `ghcr.io/badugisoft/iptime-fw-checker:X.Y.Z` 및 `:latest` 멀티아키텍처 컨테이너 이미지 빌드·푸시
   - 사용자에게 GitHub Actions / Releases 페이지 링크를 안내합니다.
