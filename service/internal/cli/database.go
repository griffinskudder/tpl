package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewDatabaseCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "database",
		Short: "Manage the database",
	}

	cmd.AddCommand(migrateCmd(app))

	return cmd
}

func migrateCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Run outstanding database migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.DB.Migrate(); err != nil {
				return fmt.Errorf("migrate: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Migrations applied successfully.")

			return nil
		},
	}
}
