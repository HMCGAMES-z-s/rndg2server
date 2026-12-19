# DEVELOPER Makefile
# @author Fred Brooker <git@gscloud.cz>

-include .env
export USER HOST DEST RNDG_PORT

BINARY := rndgd

# color definitions
ifeq ($(NO_COLOR),1)
	B :=
	L :=
	R :=
	GREEN :=
	RED :=
	YELLOW :=
	BLUE :=
else
	B := $(shell tput bold)
	L := $(shell tput dim)
	R := $(shell tput sgr0)
	GREEN := $(shell tput setaf 2)
	RED := $(shell tput setaf 1)
	YELLOW := $(shell tput setaf 3)
	BLUE := $(shell tput setaf 4)
endif

.PHONY: all build test buildtest coverage run clean help deploy

all: help

help:
	@printf "${B}${GREEN}RNDG Server Dev Console${R}\n\n"
	@printf "  ${B}%-12s${R} %s\n" "help"     "show this help"
	@printf "  ${B}%-12s${R} %s\n" "build"    "clean, tidy deps, copy to src/ and build $(BINARY)"
	@printf "  ${B}%-12s${R} %s\n" "test"     "run verbose Go test suite"
	@printf "  ${B}%-12s${R} %s\n" "buildtest" "build binary and run tests"
	@printf "  ${B}%-12s${R} %s\n" "coverage" "run race-enabled tests and print coverage"
	@printf "  ${B}%-12s${R} %s\n" "run"      "build and run $(BINARY) locally"
	@printf "  ${B}%-12s${R} %s\n" "clean"    "remove built binary and coverage artifacts"
	@printf "  ${B}%-12s${R} %s\n" "deploy"   "build and rsync files to $(USER)@$(HOST):$(DEST)"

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

buildtest: build test

coverage:
	@echo "Running coverage tests ..."
	@go test -race -coverprofile=coverage.out ./... && go tool cover -func=coverage.out

deploy: build
	@printf "Deploying to server ...\n\n"
	@rsync -ahz --progress --delay-updates \
	  2G Dockerfile docker-compose.yml rndg.hmcgames.com.conf remote/.env remote/Makefile src \
	  "$(USER)@$(HOST):$(DEST)/" | grep -E -v '/$$'