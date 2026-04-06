.PHONY: all build clean

APP_NAME=kindle-server

all: build

build:
	GOOS=linux GOARCH=amd64 go build -o $(APP_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -o $(APP_NAME)-linux-arm64 .

clean:
	rm -f kindle-server $(APP_NAME)-linux-amd64 $(APP_NAME)-linux-arm64
