VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
export CGO_ENABLED = 0
GOFLAGS_BUILD = -trimpath -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: all amd64 arm arm64 test vet clean

all: amd64

amd64 arm arm64:
	GOOS=linux GOARCH=$@ go build $(GOFLAGS_BUILD) -o ifstat-linux-$@ .

# The native build, named plainly, for local use.
ifstat: *.go go.mod
	go build $(GOFLAGS_BUILD) -o $@ .

vet:
	go vet ./...

test: vet
	go test ./...

clean:
	rm -f ifstat ifstat-linux-*
