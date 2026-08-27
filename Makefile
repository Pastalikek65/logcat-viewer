VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0")
LDFLAGS := -s -w -X main.version=$(VERSION)
.PHONY: test vet build
test:
	go test ./... -count=1 -timeout 30s
vet:
	go vet ./...
build:
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o logcat-viewer .
