package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bobbysciacchitano/thepartyline/internal/cli"
	"github.com/bobbysciacchitano/thepartyline/internal/config"
	"github.com/bobbysciacchitano/thepartyline/internal/repository/postgres"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load()

	var dsn string
	app := &cli.App{}

	root := &cobra.Command{
		Use:          "thepartyline",
		Short:        "The Party Line management CLI",
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			db, err := postgres.NewDatabase(dsn)

			if err != nil {
				return fmt.Errorf("connect to database: %w", err)
			}

			app.Config = config.Load()
			app.DB = db
			app.Repository = postgres.NewRepository(db)
			app.AccessKeys = service.NewAccessKeyService(app.Repository)
			app.Customers = service.NewCustomersService(app.Repository)
			app.Products = service.NewProductsService(app.Repository)
			app.Reservations = service.NewReservationsService(app.Config, app.Repository)

			return nil
		},
	}

	root.PersistentFlags().StringVar(&dsn, "dsn", os.Getenv("DATABASE_DSN"), "PostgreSQL connection string (or set DATABASE_DSN)")

	root.AddCommand(cli.NewDatabaseCmd(app))
	root.AddCommand(cli.NewAccessKeyCmd(app))
	root.AddCommand(cli.NewServeCmd(app))

	return root.ExecuteContext(context.Background())
}
