.PHONY: build build-ui build-api dev

build: build-ui build-api

build-ui:
	cd ui && npm ci && npx rescript build && npx vite build

build-api:
	go build -o mockapi .

dev:
	# go run does not hot-reload on .go changes — restart it manually after editing Go files.
	# rescript is compiled on save by the Vite plugin (vite.config.js rescriptPlugin).
	cd ui && npx vite & \
	go run . ; \
	wait
