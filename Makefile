include .env
export

.PHONY: swagger-goblin tidy refresh print migrate-up migrate-down run

swagger-goblin:
	swag init \
		--dir ./cmd \
		--generalInfo main.go \
		--output ./docs \
		--parseDependency \
		--parseInternal

tidy:
	go mod tidy

refresh:
	cp .env.example .env || true
	git pull origin main
	docker compose build goblin db migrate
	docker compose up -d db
	until docker compose exec db pg_isready -U $(POSTGRES_USER); do sleep 1; done
	sleep 2
	docker compose run --rm migrate
	docker compose up -d goblin nginx

migrate-up:
	docker compose run --rm migrate

migrate-down:
	docker compose run --rm migrate -path=/migrations -database=$(DATABASE_URL) down