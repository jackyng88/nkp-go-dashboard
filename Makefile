APP_NAME := nkp-go-dashboard
IMAGE ?= ghcr.io/jackyng88/$(APP_NAME)
TAG ?= 0.1.0
PLATFORM ?= linux/amd64

.PHONY: build test run docker-build docker-push kustomize-dev kustomize-prod

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

run:
	go run ./cmd/server

docker-build:
	docker build \
	  --platform $(PLATFORM) \
	  --build-arg VERSION=$(TAG) \
	  --build-arg COMMIT=$$(git rev-parse --short HEAD 2>/dev/null || echo none) \
	  --build-arg BUILD_DATE=$$(date -u +%Y-%m-%dT%H:%M:%SZ) \
	  -t $(IMAGE):$(TAG) .

docker-push: docker-build
	docker push $(IMAGE):$(TAG)

kustomize-dev:
	kubectl kustomize k8s/overlays/dev

kustomize-prod:
	kubectl kustomize k8s/overlays/prod
