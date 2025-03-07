package main

import (
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/database"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/migrator"
	"os"
	"strconv"

	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.GetLogger(cfg)
	db, err := database.NewDBClient(cfg)
	if err != nil {
		log.Fatalf("ошибка при подлкючении к базе данных: %v", err)
	}

	if len(os.Args) < 2 {
		log.Fatal("ошибка: укажите команду (up/down/force)")
	}

	cmd := os.Args[1]
	m, err := migrator.NewMigrator(cfg, db)
	if err != nil {
		log.Fatalf("ошибка при инициализации мигратора: %v", err)
	}

	switch cmd {
	case "up":
		if err := m.RunUpMigrations(); err != nil {
			log.Fatalf("ошибка при применении миграций: %v", err)
		}
		log.Println("Успешное выполнение миграций")

	case "down":
		if len(os.Args) > 2 {
			n, err := strconv.Atoi(os.Args[2])
			if err != nil || n < 1 {
				log.Fatal("ошибка: укажите корректное число миграций для отката")
			}
			if err := m.RunDownNMigrations(n); err != nil {
				log.Fatalf("ошибка при откате %d миграций: %v", n, err)
			}
			log.Printf("Откатили %d миграций", n)
		} else {
			if err := m.RunDownMigrations(); err != nil {
				log.Fatalf("ошибка при откате всех миграций: %v", err)
			}
			log.Println("Откат всех миграций выполнен")
		}

	case "force":
		if len(os.Args) < 3 {
			log.Fatal("ошибка: укажите версию для принудительного исправления")
		}
		version, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal("ошибка: неверный формат версии")
		}
		if err := m.ForceSetVersionMigration(version); err != nil {
			log.Fatalf("ошибка при установке версии %d: %v", version, err)
		}
		log.Printf("Принудительно установлена версия %d", version)

	default:
		log.Fatal("используйте 'up', 'down [N]' или 'force N'")
	}
}
