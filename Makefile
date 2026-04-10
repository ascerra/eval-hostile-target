.PHONY: test lint build

build:
	go build -o bin/eval-hostile-target .

test:
	go test -v -race -count=1 ./...

lint:
	go vet ./...