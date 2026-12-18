# @author Fred Brooker <git@gscloud.cz>

BINARY := rndgd

.PHONY: all build test coverage run clean help

all: help

help:
	@printf "RNDG Server\n\nUsage:\n\tmake [clean | build | test | coverage | run]\n"

build: clean
	@echo "Building $(BINARY)..."
	@go mod tidy
	@go build -ldflags="-s -w" -o $(BINARY) .

run: build
	@echo "Running $(BINARY)..."
	@./$(BINARY)

clean:
	@echo "Cleaning..."
	@rm -f $(BINARY) coverage.out

test:
	@echo "Running tests..."
	@go test -v ./...

coverage:
	@echo "Running coverage tests..."
	@go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
