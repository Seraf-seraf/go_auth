# note: call scripts from /scripts

.PHONY: build
build:
	docker-compose up -d --build

#Команды для создания миграций на go или sql
MIGRATION_NAME := $(wordlist 2, 2, $(MAKECMDGOALS))
sql_migration:
	@[ -n "$(MIGRATION_NAME)" ] || (echo "Ошибка: не заполнено имя миграции!" && exit 1)
	migrate create -ext sql -dir internal/database/migrations -seq $(MIGRATION_NAME)

go_migration:
	@[ -n "$(MIGRATION_NAME)" ] || (echo "Ошибка: не заполнено имя миграции!" && exit 1)
	migrate create -ext go -dir internal/database/migrations -seq $(MIGRATION_NAME)

#Запуск миграций
MIGRATION_TYPE := $(word 2, $(MAKECMDGOALS))
MIGRATION_ARG := $(word 3, $(MAKECMDGOALS))

migrate:
	@[ -n "$(MIGRATION_TYPE)" ] || (echo "Ошибка: не указан тип миграции!" && exit 1)
	@if [ -n "$(MIGRATION_ARG)" ]; then \
		go run cmd/migrator/main.go $(MIGRATION_TYPE) $(MIGRATION_ARG); \
	else \
		go run cmd/migrator/main.go $(MIGRATION_TYPE); \
	fi

%:
	@:
