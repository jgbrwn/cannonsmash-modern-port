.PHONY: all build test smoke fmt vet clean

BINARY := build/csmash

all: test build

build:
	mkdir -p build
	go build -trimpath -o $(BINARY) ./cmd/csmash

test:
	go test ./...

smoke: build
	xvfb-run -a -s '-screen 0 1280x800x24' env LIBGL_ALWAYS_SOFTWARE=1 \
		$(BINARY) -mute -demo -smoke-frames 20 -screenshot /tmp/csmash-smoke.png

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

clean:
	rm -f $(BINARY)
