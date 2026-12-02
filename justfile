e2e: format vet test build smoke

build:
	go build -o gh-next-pr

smoke:
	./gh-next-pr cli/cli

format:
	gofmt -w *.go

test:
	go test ./...

vet:
	go vet ./...

update:
	go get go@latest
	go get -u ./...
	go mod tidy

outdated:
	go list -m -u

release version:
	gh workflow run release.yml --field version={{version}}
	@echo 'Triggered release {{version}}…'
