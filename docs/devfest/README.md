# 2026 DevFest Golang Korea · GOGO

**2026년 12월 13일 일요일 13:00–15:00 KST** · 로컬호스트 Web3 · GDG Golang Korea 주최

[GitHub 저장소](https://github.com/kmellon-p/gogo) · [v0.1.0 릴리스](https://github.com/kmellon-p/gogo/releases/tag/v0.1.0) · [태그 소스](https://github.com/kmellon-p/gogo/tree/v0.1.0)

## 120분 동안 만드는 결과물

행사에서는 세 트랙 중 하나를 선택합니다. GOGO는 **Build** 트랙으로 구성했습니다. 재사용 가능한 Go 패키지 [tokenmeter](../../tokenmeter/README.md)를 만들고, 이 패키지를 사용하는 터미널 레이싱 게임으로 시연합니다.

| 트랙 | 목표 | 제출물 |
| --- | --- | --- |
| **Build · GOGO** | Go 모듈 설계, 테스트, 공개 배포 | GitHub 공개 저장소와 `v0.1.0` 태그 |
| Contribute | 오픈소스 이슈를 골라 코드·문서·테스트 개선 | 제출한 PR 링크 |
| Reverse | 관심 있는 Go 라이브러리의 설계와 동작 분석 | 코드 분석 노트와 3분 공유 |

## 행사 진행표

| 시간 | 현장 진행 | GOGO 진행안 |
| --- | --- | --- |
| 13:00–13:10 | 오프닝, 규칙 안내와 착석 | Build 테이블에서 Go와 GitHub 인증 확인 |
| 13:10–14:30 | 핸즈온 스프린트 | 토큰 집계 20분, 주행과 화면 30분, 테스트 15분, 태그와 설치 검증 15분 |
| 14:30–14:55 | 고퍼 쇼케이스 | [2분 30초 데모](showcase.md)로 사용량 집계와 드리프트 시연 |
| 14:55–15:00 | 단체 사진과 클로징 | 제출 링크 공유 후 자유 네트워킹 |

## 현장 준비와 제출

- 개인 노트북과 충전기를 준비하고 Go, Git, 편집기를 설치합니다. 한 줄 아이디어는 “AI 코딩에 쓴 토큰을 레이싱 연료로 쓴다면?”입니다.
- 프로젝트 루트에서 `go version`, `go test ./...`, `git --version`을 실행합니다. GitHub 인증은 `gh auth status` 또는 SSH로 확인합니다.
- 발표 전에 [분할 화면](../screen.md)을 준비하고 `gogo auto -duration 45s`로 한 판 연습합니다.
- [배포 가이드](release.md)에 따라 공개 저장소와 태그를 확인하고 빈 모듈에서 `go get`을 검증합니다. 제출 시 저장소와 태그의 실제 URL을 함께 보냅니다.
