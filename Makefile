IMG ?= ghcr.io/yulintan/cluster-api-bootstrap-provider-ignition:latest

.PHONY: fmt
fmt:
	gofmt -w ./api ./cmd ./internal

.PHONY: test
test: fmt
	go test ./...

.PHONY: build
build: fmt
	go build ./cmd/manager

.PHONY: docker-build
docker-build:
	docker build -t $(IMG) .

.PHONY: docker-push
docker-push:
	docker push $(IMG)

.PHONY: install
install:
	kubectl apply -k config/default
