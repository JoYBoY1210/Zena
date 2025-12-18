.PHONY: build test run clean

BINARY=zena
CMD=./cmd/$(BINARY)

build:
	go build -o $(BINARY) $(CMD)

test:
	go test ./...

run:
	go run $(CMD)

clean:
	rm -rf $(BINARY)	
