alias b := build
alias r := run
alias rs := release

build: ensure-bin build-go

ensure-bin:
	mkdir -p ./bin

ensure-release:
	mkdir -p ./release

build-go:
	go build -o ./bin/stress-test ./cmd/stress-test

build-release:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build --ldflags '-s -w -extldflags "-static"' -tags musl,netgo,osusergo -o ./release/stress-test ./cmd/stress-test

release: ensure-release build-release compress-bin

run: build
	./bin/stress-test api

compress-bin:
	upx ./release/stress-test