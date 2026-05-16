setup:
	cp -n .env.example .env || true

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

seed:
	docker compose exec -T postgres psql -U pguser -d aggregator < scripts/seed.sql

demo:
	bash scripts/demo.sh

swagger:
	swag init -g cmd/api/main.go -o docs

run:
	go run cmd/api/main.go

bootstrap: setup
	docker compose up --build -d
	sleep 5
	make seed