.PHONY: test build clean

test:
	go test ./...

build:
	mkdir -p bin
	go build -trimpath -ldflags "-s -w" -o bin/ctash ./cmd/ctash

clean:
	rm -rf bin dist coverage.out
