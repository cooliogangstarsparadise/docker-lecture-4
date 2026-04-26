APP_NAME=registry-demo
VERSION=1.0.0
REGISTRY=localhost:5001
IMAGE=$(APP_NAME):$(VERSION)
REGISTRY_IMAGE=$(REGISTRY)/$(IMAGE)
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

.PHONY: run build registry-up registry-down docker-build docker-tag docker-push catalog tags app-up app-down demo-curl

run:
	go run .

build:
	go build -o bin/$(APP_NAME) .

registry-up:
	docker compose up -d registry

registry-down:
	docker compose down

docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(IMAGE) .

docker-tag:
	docker tag $(IMAGE) $(REGISTRY_IMAGE)

docker-push:
	docker push $(REGISTRY_IMAGE)

catalog:
	curl http://$(REGISTRY)/v2/_catalog

tags:
	curl http://$(REGISTRY)/v2/$(APP_NAME)/tags/list

app-up:
	docker compose up -d app-from-registry

app-down:
	docker compose rm -sf app-from-registry

demo-curl:
	curl "http://localhost:8080/api/slug?text=Push%20this%20image"
