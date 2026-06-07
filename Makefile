include .env

migrate-create:
	goose create $(name) sql -dir migrations/

migrate-up:
	goose postgres ${DATABASE_URL} -dir migrations/ up

migrate-down:
	goose postgres ${DATABASE_URL} -dir migrations/ down