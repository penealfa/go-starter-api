.PHONY: build run migrate up down

build:
	docker-compose build

run:
	docker-compose up

migrate:
	docker-compose exec app migrate -path migrations -database "postgres://postgres:secretpassword@db:5432/restapi_db?sslmode=disable" up

up:
	docker-compose up -d

down:
	docker-compose down