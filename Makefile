.PHONY: all generate build run test clean

all: build

generate:
	go generate ./...

build: generate
	go build -o bin/aoc ./cmd/aoc

run: build
	./bin/aoc --year $(year) --day $(day) $(if $(input),--input $(input))

test:
	go test ./...

clean:
	rm -rf bin
