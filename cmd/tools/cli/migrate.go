package cli

import (
	"errors"
	"strconv"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/internal/config"
	"gitlab.event-horizon.systems/tasurtspb/ritm-sso/tools/migrator"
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
			const appCtx = "cli.newMigrateUpCmd"
			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				zap.L().Fatal(appCtx+": error creating migrator", zap.Error(errors.Join(ErrCreatingMigrator, err)))
			}

			if err = m.RunUpMigrations(); err != nil {
				zap.L().Fatal(appCtx+": error executing migrations", zap.Error(errors.Join(ErrExecMigration, err)))
			}

			zap.L().Info(appCtx + ": выполнено")
		},
	}
}

func newMigrateDownCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Откатить все миграции",
		Run: func(cmd *cobra.Command, args []string) {
			const appCtx = "cli.newMigrateDownCmd"
			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				zap.L().Fatal(appCtx+": error creating migrator", zap.Error(errors.Join(ErrCreatingMigrator, err)))
			}

			if err = m.RunDownMigrations(); err != nil {
				zap.L().Fatal(appCtx+": error executing migrations", zap.Error(errors.Join(ErrExecMigration, err)))
			}

			zap.L().Info(appCtx + ": выполнено")
		},
	}
}

func newMigrateDownNCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "down-n <steps>",
		Short: "Откатить миграции на заданное количество шагов",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			const appCtx = "cli.newMigrateDownNCmd"
			steps, err := strconv.Atoi(args[0])
			if err != nil {
				zap.L().Fatal(appCtx+": неверное число миграций", zap.Error(errors.Join(errors.New("неверное число миграций для отката"), err)))
			}

			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				zap.L().Fatal(appCtx+": error creating migrator", zap.Error(errors.Join(ErrCreatingMigrator, err)))
			}

			if err = m.RunDownNMigrations(steps); err != nil {
				zap.L().Fatal(appCtx+": error executing migrations", zap.Error(errors.Join(ErrExecMigration, err)))
			}

			zap.L().Info(appCtx + ": выполнено")
		},
	}
}

func newMigrateForceVersionCmd(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "force <version>",
		Short: "Установить определённую версию миграций",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			const appCtx = "cli.newMigrateForceVersionCmd"
			version, err := strconv.Atoi(args[0])
			if err != nil {
				zap.L().Fatal(appCtx+": неверная версия", zap.Error(errors.Join(errors.New("неверная версия"), err)))
			}

			m, err := migrator.NewMigrator(cfg)
			if err != nil {
				zap.L().Fatal(appCtx+": error creating migrator", zap.Error(errors.Join(ErrCreatingMigrator, err)))
			}

			if err = m.ForceSetVersionMigration(version); err != nil {
				zap.L().Fatal(appCtx+": error executing migrations", zap.Error(errors.Join(ErrExecMigration, err)))
			}

			zap.L().Info(appCtx + ": выполнено")
		},
	}
}
