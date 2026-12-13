# GOGO의 동작 원리

## 디렉터리

| 경로 | 담당하는 일 |
| --- | --- |
| [main.go](../main.go) | 실행 진입점과 종료 코드 |
| [tokenmeter](../tokenmeter) | CLI 로그의 새 사용량 집계와 과거 이벤트 추출 |
| [internal/game/cli.go](../internal/game/cli.go) | 명령어, 키 입력, 사용량 측정 시작 |
| [internal/game/room.go](../internal/game/room.go) | TCP 연결, 대기실, 출발 신호, 경기 진행 |
| [internal/game/race.go](../internal/game/race.go) | 연료, 움직임, 드리프트, 충돌, 랩 수 |
| [internal/game/replay.go](../internal/game/replay.go) | 과거 사용량에 맞춘 봇 가속과 연료 충전 |
| [screen.go](../internal/game/screen.go) · [vehicle.go](../internal/game/vehicle.go) · [display.go](../internal/game/display.go) | 도로와 차량 그리기, 터미널 출력 |
| [docs/images](images) · [docs/devfest](devfest) | 화면 자료와 행사 발표 문서 |

## 토큰 하나가 차를 움직이기까지

1. 출발등이 꺼지면 각 운전자의 CLI가 `tokenmeter.New()`로 기준 시각을 잡습니다. 관전자는 집계하지 않습니다.
2. `Poll()`이 파일별로 마지막으로 읽은 위치를 기억합니다. 줄바꿈 없이 끝난 기록은 다음 호출에서 다시 읽습니다. Codex TUI가 `source=vscode`를 쓰는 경우에는 `originator=codex-tui`도 확인합니다.
3. 클라이언트는 두 도구의 누적 합계를 호스트로 보냅니다. 호스트가 직전 합계와의 차이를 100으로 나누므로 같은 값이 반복돼도 연료가 중복 충전되지 않습니다.
4. 호스트는 초당 25번 주행 상태를 갱신합니다. 연료 1로 거리 4를 달리고, 거리 2,400을 채우면 한 바퀴입니다. 결승선을 넘자마자 충돌로 밀려나도 이미 기록한 랩은 유지됩니다.
5. 각 화면은 호스트가 보낸 차량 상태를 그립니다. 터미널 출력이 밀리면 오래된 프레임을 건너뜁니다.

솔로에서는 `History()`가 과거 응답의 시간과 토큰 증가분만 뽑습니다. 봇은 첫 이벤트를 출발 시점으로 옮겨 재생합니다. 토큰이 몰리면 가속 효과가 커지고 시간이 지나면서 줄어듭니다.

## 로컬 검증

프로젝트 루트에서 실행합니다.

```sh
go test ./...
go vet ./...
go build -o gogo .
./gogo auto -duration 45s
```

멀티플레이는 터미널 세 개에서 아래 명령을 하나씩 실행합니다. `ABCD2345`를 첫 창의 방 코드로 바꾸세요.

```sh
./gogo host -addr 127.0.0.1:7777 -name RIN -duration 15s
./gogo join -auto -name JIN 127.0.0.1:7777 ABCD2345
./gogo watch 127.0.0.1:7777 ABCD2345
```

두 번째 창에서 R을 누르고 첫 창에서 S를 누릅니다. 세 창의 출발등과 남은 시간이 일치하는지, 관전 창에서 Tab으로 시점을 바꿀 수 있는지 확인합니다.
