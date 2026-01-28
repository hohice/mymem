# MemSelf Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
BINARY_NAME=memself
BINARY_UNIX=$(BINARY_NAME)_unix
BINARY_FOLDER=bin

# Build targets
.PHONY: build test clean install run deps

build: 
	mkdir -p $(BINARY_FOLDER)
	$(GOBUILD) -o $(BINARY_FOLDER)/$(BINARY_NAME) -v ./cmd/memself/main.go

test: 
	$(GOTEST) -v ./...

test-race:
	$(GOTEST) -race -v ./...

clean: 
	$(GOCLEAN)
	rm -rf $(BINARY_FOLDER)

install: 
	$(GOGET) -v ./...

run:
	mkdir -p $(BINARY_FOLDER)
	$(GOBUILD) -o $(BINARY_FOLDER)/$(BINARY_NAME) -v ./cmd/memself/main.go
	./$(BINARY_FOLDER)/$(BINARY_NAME)

deps:
	go mod tidy
	go mod vendor

# Cross compilation
build-linux:
	mkdir -p $(BINARY_FOLDER)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_FOLDER)/$(BINARY_UNIX) -v ./cmd/memself/main.go

build-all: build build-linux

# Quick build using script
build-script:
	./build.sh