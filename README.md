# agent-session-vault

Local archive for coding-agent sessions. One file, `asv`. It reads session stores, keeps the original bytes, and reconciles counts so a silent empty scan cannot look like success.

This repository is the implementation. The measurement notes for the first Windows pass are in [research](research/). macOS and a rollback Linux VM were not available on 2026-12-03, so those columns stay unmeasured.

```
go test ./...
go build -ldflags "-X main.version=dev" -o asv.exe ./cmd/asv
asv.exe --version
```

On this Windows machine Smart App Control blocks unsigned test binaries, so the suite was run in the local `golang:1.25-bookworm` image:

```
docker run --rm -v ${PWD}:/src -w /src -e GOTOOLCHAIN=local golang:1.25-bookworm go test ./...
```

`asv --version` printed `0.0.0-e2e` in that image. Cross-builds for windows/amd64, darwin/arm64, and linux/arm64 completed there. The Windows exe was not executed on the host.

Cross-compile (pure Go, `CGO_ENABLED=0`):

```
$env:CGO_ENABLED='0'; $env:GOOS='linux'; $env:GOARCH='amd64'; go build -o asv-linux-amd64 ./cmd/asv
$env:GOOS='darwin'; $env:GOARCH='arm64'; go build -o asv-darwin-arm64 ./cmd/asv
$env:GOOS='windows'; $env:GOARCH='amd64'; go build -o asv.exe ./cmd/asv
```
