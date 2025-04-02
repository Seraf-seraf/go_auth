# note: call scripts from /scripts

up:
	docker-compose up -d --build

down:
	docker-compose down

#Команды для создания миграций на go или sql
MIGRATION_NAME := $(wordlist 2, 2, $(MAKECMDGOALS))
sql_migration:
	@[ -n "$(MIGRATION_NAME)" ] || (echo "Ошибка: не заполнено имя миграции!" && exit 1)
	migrate create -ext sql -dir internal/database/migrations -seq $(MIGRATION_NAME)

go_migration:
	@[ -n "$(MIGRATION_NAME)" ] || (echo "Ошибка: не заполнено имя миграции!" && exit 1)
	migrate create -ext go -dir internal/database/migrations -seq $(MIGRATION_NAME)

start_server:
	go run cmd/app/main.go

test:
	go test -coverprofile=test/coverage/coverage.out ./... && \
    go tool cover -html=test/coverage/coverage.out -o test/coverage/coverage.html

.PHONY: up down sql_migration go_migration start_server test proto
