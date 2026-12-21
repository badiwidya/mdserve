.PHONY: build check fmt test vet clean

build:
	go build .

fmt:
	gofmt -w .

check: fmt vet test

test:
	go test -race ./...

vet:
	go vet ./...

clean:
	go clean .
