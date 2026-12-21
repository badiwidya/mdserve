.PHONY: build check fmt test vet clean

build:
	go build -tags netgo,nethttpomithttp2 -trimpath -ldflags="-s -w" .

fmt:
	gofmt -w .

check: fmt vet test

test:
	go test -race ./...

vet:
	go vet ./...

clean:
	go clean .
