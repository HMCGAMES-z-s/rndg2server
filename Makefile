# @author Fred Brooker <git@gscloud.cz>

BINARY := rndgd

.PHONY: all build run clean help

all: help

help:
	@echo "\nUsage: make [build | run]"

build: clean
	@echo "Building $(BINARY)..."
	@go mod vendor
	@go mod download
	@go mod verify
	@go mod tidy
	@go build -ldflags="-s -w" -o $(BINARY) .

run: clean build
	@echo "Running $(BINARY)..."
	@./$(BINARY)

clean:
	@echo "Cleaning..."
	@rm -f $(BINARY)
