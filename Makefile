APP_NAME=app
GO=go
MIGRATE=sql-migrate
ENV=development

.PHONY: run migrate-users migrate-all rollback-users rollback-gifts

dev:
	$(GO) run main.go

swagger:
	swag init -g main.go -o ./docs


migrate-users:
	$(MIGRATE) up -config=domain/users/dbconfig.yml -env=$(ENV)
migrate-gifts:
	$(MIGRATE) up -config=domain/gifts/dbconfig.yml -env=$(ENV)

migrate-all: migrate-users migrate-gifts

rollback-users:
	$(MIGRATE) down -config=domain/users/dbconfig.yml -env=$(ENV)

rollback-gifts:
	$(MIGRATE) down -config=domain/gifts/dbconfig.yml -env=$(ENV)
