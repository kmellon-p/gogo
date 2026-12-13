# Build 트랙 · v0.1.0 배포 가이드

목표 모듈 경로는 `github.com/kmellon-p/gogo`입니다. 게임은 루트의 실행 패키지이고, 다른 Go 프로젝트에서 가져다 쓰는 패키지는 `tokenmeter`입니다.

## 로컬에서 먼저 확인하기

프로젝트 루트에서 실행합니다. 아래 예시는 임시 디렉터리에 별도 소비자 모듈을 만들고 로컬 소스를 연결합니다.

```sh
go test ./...
go vet ./...
go build -o gogo .
project_dir="$PWD"
demo_dir="$(mktemp -d)"
cd "$demo_dir"
go mod init example.com/gogo-demo
go mod edit -replace "github.com/kmellon-p/gogo=$project_dir"
go get github.com/kmellon-p/gogo/tokenmeter@v0.1.0
```

[사용 예제](../../tokenmeter/README.md)를 이 디렉터리의 `main.go`에 저장하고 `go run .`으로 확인합니다. Ctrl+C로 종료하고 `cd "$project_dir"`로 돌아옵니다.

## GitHub에 첫 버전 공개하기

저장소 소유자, 라이선스, 공개할 화면 자료를 정한 뒤 진행합니다. 아래 명령은 로컬 main 브랜치에 배포할 커밋과 `v0.1.0` 태그가 있을 때 사용합니다. 태그가 없다면 배포 커밋에서 `git tag -a v0.1.0 -m "GOGO — Token Grand Prix"`로 생성합니다.

```sh
gh auth status
git status --short
git show --stat v0.1.0
gh repo create kmellon-p/gogo --public --source=. --remote=origin
git push origin main refs/tags/v0.1.0
```

## 공개 버전 설치와 제출 링크 확인

빈 디렉터리에서 로컬 경로 대체 없이 패키지와 게임을 각각 설치합니다.

```sh
cd "$(mktemp -d)"
go mod init example.com/gogo-check
go get github.com/kmellon-p/gogo/tokenmeter@v0.1.0
go doc github.com/kmellon-p/gogo/tokenmeter
go install github.com/kmellon-p/gogo@v0.1.0
gh repo view kmellon-p/gogo --json visibility,url
gh api repos/kmellon-p/gogo/git/ref/tags/v0.1.0 --jq .ref
```

저장소가 PUBLIC이고 태그가 조회되면 아래 두 주소로 행사 결과물을 제출합니다.

- 저장소 `https://github.com/kmellon-p/gogo`
- 태그 `https://github.com/kmellon-p/gogo/tree/v0.1.0`
