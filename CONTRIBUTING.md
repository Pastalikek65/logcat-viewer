# Contributing to logcat-viewer

```bash
git clone https://github.com/Pastalikek65/logcat-viewer.git
cd logcat-viewer
go vet ./...
go test ./... -count=1 -timeout 30s
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o logcat-viewer .
./logcat-viewer
```

PRs: fork → feat/name → test → open PR.
