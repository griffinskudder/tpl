package handler

import (
	"net/http"

	"github.com/bobbysciacchitano/thepartyline/internal/config"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/bobbysciacchitano/thepartyline/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type contextkey string

type Handler struct {
	config       config.Config
	repository   repository.Repository
	accesskeys   *service.AccessKeyService
	customers    *service.CustomersService
	products     *service.ProductsService
	reservations *service.ReservationsService
}

const maxRequestBodyBytes = 1 << 20 // 1 MB

func NewRouter(
	cfg config.Config,
	repository repository.Repository,
	accesskeys *service.AccessKeyService,
	customers *service.CustomersService,
	products *service.ProductsService,
	reservations *service.ReservationsService,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

			next.ServeHTTP(w, r)
		})
	})

	handler := &Handler{
		config:       cfg,
		repository:   repository,
		accesskeys:   accesskeys,
		customers:    customers,
		products:     products,
		reservations: reservations,
	}

	r.Group(func(r chi.Router) {
		r.Use(handler.AuthorizationMiddleware)

		r.Get("/customers", handler.ListCustomers)
		r.Post("/customers", handler.CreateCustomer)

		r.Route("/customers/{customerID}", func(r chi.Router) {
			r.Use(handler.CustomerMiddleware)

			r.Get("/", handler.GetCustomer)
			r.Patch("/", handler.UpdateCustomer)
			r.Delete("/", handler.DeleteCustomer)
		})

		r.Get("/products", handler.ListProducts)
		r.Post("/products", handler.CreateProduct)

		r.Route("/products/{productID}", func(r chi.Router) {
			r.Use(handler.ProductMiddleware)

			r.Get("/", handler.GetProduct)
			r.Patch("/", handler.UpdateProduct)
			r.Delete("/", handler.DeleteProduct)

			r.Get("/variants", handler.ListProductVariants)
			r.Post("/variants", handler.CreateProductVariant)

			r.Route("/variants/{variantID}", func(r chi.Router) {
				r.Use(handler.ProductVariantMiddleware)

				r.Get("/", handler.GetProductVariant)
				r.Patch("/", handler.UpdateProductVariant)
				r.Delete("/", handler.DeleteProductVariant)
			})
		})

		r.Post("/reservations", handler.CreateReservation)

		r.Route("/reservations/{reservationID}", func(r chi.Router) {
			r.Use(handler.ReservationMiddleware)

			r.Get("/", handler.GetReservation)
			r.Patch("/", handler.UpdateReservation)
			r.Delete("/", handler.DeleteReservation)
		})
	})

	return r
}
