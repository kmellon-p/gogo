# GOGO — Token Grand Prix

**어차피 태울 토큰, 레이스라도 하자.**

GOGO는 Codex CLI와 Claude Code에서 쓴 토큰으로 연료를 채우는 터미널 레이싱 게임입니다. 산악 코스 **Ridge Pass**에서 한 시간 동안 가장 많은 바퀴를 완주하면 우승합니다. 동점이면 공동 순위입니다.

[DevFest 2026 · Build 트랙](docs/devfest/README.md) · [2분 30초 시연 대본](docs/devfest/showcase.md) · [플레이 가이드](docs/play.md)

## Ridge Pass 한 판

[![출발 신호등 다섯 개가 켜진 Ridge Pass · 클릭하면 MP4 영상이 열립니다](docs/images/start.png)](https://raw.githubusercontent.com/kmellon-p/gogo/v0.1.0/docs/video/gogo.mp4)

[▶ 플레이 영상 보기 · 50초](https://raw.githubusercontent.com/kmellon-p/gogo/v0.1.0/docs/video/gogo.mp4) · [MP4 다운로드](https://github.com/kmellon-p/gogo/releases/download/v0.1.0/gogo.mp4) · [전체 갤러리](docs/screen.md)

| 길막 · B | 드리프트 · ← + D | 퍼펙트 부스트 |
| --- | --- | --- |
| ![주황색 차단선이 펼쳐진 차량](docs/images/block.png) | ![파란 스파크를 튀기는 드리프트](docs/images/drift.png) | ![퍼펙트 드리프트 가속](docs/images/boost.png) |

## 화면 한눈에 보기

![왼쪽 GOGO의 산악 코스, 순위와 연료 계기판, 오른쪽 Codex CLI 대화창](docs/images/gogo-codex.png)

왼쪽에서 레이스를 켜고 오른쪽에서 코딩하세요. 왼쪽 상단의 `LAPS`는 완주한 바퀴 수, 하단의 `FUEL`은 지금 쓸 수 있는 연료입니다. 경기 시작 후 두 CLI에서 새로 쓴 **100토큰당 연료 1**이 들어옵니다. 한 바퀴에 약 600이 듭니다. [화면 읽는 법](docs/screen.md)

## 45초 만에 첫 경기 달리기

Go 1.27.1 이상과 256색을 지원하는 터미널을 준비하세요. macOS에서 테스트했습니다. 최소 창 크기는 56열 × 20행이고, 90열 × 32행 정도면 미니맵까지 보입니다.

아래 명령으로 v0.1.0을 설치하고 실행하세요. AI 도구를 설치하지 않아도 출발 연료로 첫 경기를 달릴 수 있습니다.

```sh
go install github.com/kmellon-p/gogo@v0.1.0
export PATH="$(go env GOPATH)/bin:$PATH"
gogo auto -duration 45s
```

트랙 위에 빨간 신호등 다섯 개가 차례로 켜집니다. 3초 뒤 불이 모두 꺼지고 **GO!**가 뜨면 경기가 시작됩니다.

차가 출발하면 **←를 누른 직후 D**를 눌러 보세요. 차가 왼쪽으로 미끄러지며 뒷바퀴에서 스파크가 튑니다. **A**를 누르면 다시 자동으로 달립니다.

직접 빌드하려면 소스 폴더에서 `go run . auto -duration 45s`를 실행하세요.

## 다음 경기

- **혼자**  `gogo auto`를 실행하면 과거 Claude와 Codex 사용 기록을 재생하는 봇과 달립니다. 기록이 없으면 일반 봇이 출전합니다.
- **친구와**  `gogo host -name RIN`으로 방을 여세요. 참가자는 **R**로 준비하고 호스트는 **S**로 출발합니다. [참가 및 관전 명령](docs/play.md#친구와-달리기)
- **코드로**  별도 Go 프로그램에서도 [tokenmeter](tokenmeter/README.md)로 CLI 사용량을 읽을 수 있습니다.

[문서 전체 보기](docs/README.md) · [프로젝트 구조와 테스트](docs/architecture.md) · [v0.1.0 배포 가이드](docs/devfest/release.md)

## 라이선스

[Apache License 2.0](LICENSE)
