# tokenmeter

Codex CLI와 Claude Code가 로컬에 저장한 JSONL 파일에서 토큰 수를 읽는 Go 패키지입니다. 표준 라이브러리만 사용합니다.

## 설치

```sh
go get github.com/kmellon-p/gogo/tokenmeter@v0.1.0
```

## 사용 예

아래 코드를 별도 Go 모듈의 `main.go`로 저장하세요. [v0.1.0 배포 가이드](../docs/devfest/release.md)에서 로컬 연결과 공개 버전 설치 방법을 확인할 수 있습니다.

```go
package main

import (
    "fmt"
    "time"

    "github.com/kmellon-p/gogo/tokenmeter"
)

func main() {
    meter := tokenmeter.New()
    claude, codex := meter.History()
    fmt.Printf("기록된 이벤트 수  Claude %d / Codex %d\n", len(claude), len(codex))

    for {
        usage := meter.Poll()
        fmt.Printf("시작 후 토큰  Claude %d / Codex %d\n", usage.Claude, usage.Codex)
        time.Sleep(time.Second)
    }
}
```

- `New()`는 시작 시각과 디렉터리를 결정합니다. [기본 경로 및 환경 변수](../docs/play.md#사용량이-0-tk에-머물-때)를 참고하세요.
- `Poll()`은 시작 후의 누적값을 돌려줍니다. 한 인스턴스는 한 고루틴에서 순차 호출하세요. 기록이 없거나 읽을 수 없는 파일은 건너뜁니다.
- `History()`는 시작 전 기록에서 Claude, Codex 순서로 두 개의 이벤트 슬라이스를 반환합니다. 각 도구별로 사용 가능한 최신 파일의 마지막 한 시간을 읽습니다. `Event.At`은 시각, `Event.Tokens`는 증가분입니다.
