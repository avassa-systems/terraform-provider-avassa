default: fmt lint install generate

build:
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

generate:
	cd tools; go generate ./...

fmt:
	gofmt -s -w -e .

test:
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc:
	@if [ -z "$$AVASSA_API_URL" ] || [ -z "$$AVASSA_AUTH_TOKEN" ]; then \
		echo "AVASSA_API_URL and AVASSA_AUTH_TOKEN must be set"; \
		exit 1; \
	fi
	TF_ACC=1 go test -v -cover -timeout 120m ./internal/provider/...

.PHONY: fmt lint test testacc build install generate
