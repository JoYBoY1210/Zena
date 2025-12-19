.PHONY: build test run clean

BINARY=zena
CLI=./cli/src

build:
	go build -o $(BINARY) $(CLI)

test:
	go test ./...

run:
	go run $(CLI)

clean:
	rm -rf $(BINARY)	
