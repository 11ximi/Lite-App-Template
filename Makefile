.PHONY: dev test check build init

dev:
	go tool mygo dev

test:
	CGO_ENABLED=0 go test -v -count=1 ./...

check:
	CGO_ENABLED=0 go test -count=1 ./...
	CGO_ENABLED=0 go build ./...
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
	go tool mygo vet .

build:
	CGO_ENABLED=0 go tool mygo build

# Example: make init NAME="Lite Notes" MODULE="github.com/11ximi/Lite-Notes"
init:
	@test -n "$(NAME)" && test -n "$(MODULE)" || (echo 'Usage: make init NAME="Lite Notes" MODULE="github.com/11ximi/Lite-Notes"' && exit 1)
	go run ./scripts/init -name "$(NAME)" -module "$(MODULE)"
	go mod tidy
	$(MAKE) check
