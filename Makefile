.PHONY: test coverage build mocks

test:
	go test -v ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

build:
	wails build

mocks:
	mockery