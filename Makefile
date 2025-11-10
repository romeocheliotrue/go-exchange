.PHONY: up down test-api test-api-critical test smoke

up:
	docker compose up --build -d

down:
	docker compose down -v

test-api:
	docker run --rm -v $(PWD)/docs/postman_collection.json:/etc/newman/collection.json \
		postman/newman:alpine run /etc/newman/collection.json --env-var baseUrl=http://host.docker.internal:30001 --delay-request 100

test-api-critical:
	docker run --rm -v $(PWD)/docs/postman_collection.json:/etc/newman/collection.json \
		postman/newman:alpine run /etc/newman/collection.json --folder "1. Critical - FormPayment" --env-var baseUrl=http://host.docker.internal:30001 --delay-request 100

test:
	go test ./...

smoke:
	bash scripts/run_smoke.sh
