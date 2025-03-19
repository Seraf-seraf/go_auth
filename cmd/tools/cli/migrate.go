package cli

import (
	"errors"
	"github.com/spf13/cobra"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/pkg/config"
	"gitlab.event-horizon.systems/serafim/ritm-sso/tools/migrator"
	"log"
	"strconv"
)

var (
	ErrExecMigration    = errors.New("ошибка выполнения миграций")
	ErrCreatingMigrator = errors.New("ошибка создания мигратора")
)

func NewMigrateCmd(cfg *config.Config) *cobra.Command {
	migrateCmd := &cobra.Command{
		Use:   "migrate",
		Short: "migrate CLI",
	}

	migrateCmd.AddCommand(newMigrateUpCmd(cfg))
	migrateCmd.AddCommand(newMigrateDownCmd(cfg))
	migrateCmd.AddCommand(newMigrateDownNCmd(cfg))
	migrateCmd.AddCommand(newMigrateForceVersionCmd(cfg))

	return migrateCmd
}

func newMigrateUpCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Применить все миграции",
		Run: func(cmd *cobra.Command, args []string) {
			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				log.Fatal("error: ", errors.Join(ErrCreatingMigrator, err))
			}

			if err = m.RunUpMigrations(); err != nil {
				log.Fatal("error: ", errors.Join(ErrExecMigration, err))
			}

			log.Println("Выполнено")
		},
	}
}

func newMigrateDownCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Откатить все миграции",
		Run: func(cmd *cobra.Command, args []string) {
			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				log.Fatal("error: ", errors.Join(ErrCreatingMigrator, err))
			}

			if err = m.RunDownMigrations(); err != nil {
				log.Fatal("error: ", errors.Join(ErrExecMigration, err))
			}

			log.Println("Выполнено")
		},
	}
}

func newMigrateDownNCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "down-n <steps>",
		Short: "Откатить миграции на заданное количество шагов",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			steps, err := strconv.Atoi(args[0])
			if err != nil {
				log.Fatal("error: ", errors.Join(errors.New("неверное число миграций для отката"), err))
			}

			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				log.Fatal("error: ", errors.Join(ErrCreatingMigrator, err))
			}

			if err = m.RunDownNMigrations(steps); err != nil {
				log.Fatal("error: ", errors.Join(ErrExecMigration, err))
			}

			log.Println("Выполнено")
		},
	}
}

func newMigrateForceVersionCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "force <version>",
		Short: "Установить определённую версию миграций",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			version, err := strconv.Atoi(args[0])
			if err != nil {
				log.Fatal("error:", errors.Join(errors.New("неверная версия"), err))
			}

			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				log.Fatal("error: ", errors.Join(ErrCreatingMigrator, err))
			}

			if err = m.ForceSetVersionMigration(version); err != nil {
				log.Fatal("error: ", errors.Join(ErrExecMigration, err))
			}

			log.Println("Выполнено")
		},
	}
}
