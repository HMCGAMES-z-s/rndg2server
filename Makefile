# DEVELOPER Makefile
# @author Fred Brooker <git@gscloud.cz>

-include .env
export USER HOST DEST RNDG_PORT

BINARY := rndgd

.PHONY: all build test coverage run clean help deploy

all: help

help:
	@printf "RNDG Server\n\nUsage:\n\tmake [clean | build | test | coverage | run | deploy]\n"

build: clean
	@echo "Building $(BINARY) ..."
	@go mod tidy
	@cp -f go.mod rndgd.go src/
	@go build -ldflags="-s -w" -o $(BINARY) .

run: build
	@echo "Running $(BINARY) ..."
	@./$(BINARY)

clean:
	@echo "Cleaning ..."
	@rm -f $(BINARY) coverage.out

test:
	@echo "Running tests ..."
	@go test -v ./...

coverage:
	@echo "Running coverage tests ..."
	@go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out

deploy: build
	@printf "Deploying to server ...\n\n"
	@rsync -ahz --progress --delay-updates \
	  2G Dockerfile docker-compose.yml rndg.hmcgames.com.conf remote/.env remote/Makefile src \
	  "$(USER)@$(HOST):$(DEST)/" | grep -E -v '/$$'
