package cli

import (
	"github.com/bobbysciacchitano/thepartyline/internal/config"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/bobbysciacchitano/thepartyline/internal/repository/postgres"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
)

// App holds the initialised dependencies available to all CLI commands.
// It is populated by PersistentPreRunE on the root command before any RunE fires.
type App struct {
	Config       config.Config
	DB           *postgres.Database
	Repository   repository.Repository
	AccessKeys   *service.AccessKeyService
	Customers    *service.CustomersService
	Products     *service.ProductsService
	Reservations *service.ReservationsService
}
