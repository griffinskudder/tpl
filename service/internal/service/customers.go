package service

import (
	"context"
	"errors"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/google/uuid"
)

type CustomersService struct {
	repository repository.Repository
}

func NewCustomersService(repository repository.Repository) *CustomersService {
	return &CustomersService{
		repository: repository,
	}
}

type CreateCustomerParameters struct {
	Name            string
	Surname         string
	Email           string
	Phone           string
	Subject         *string
	BillingAddress  *models.Address
	ShippingAddress *models.Address
}

type UpdateCustomerParameters struct {
	Name            *string
	Surname         *string
	Email           *string
	Phone           *string
	Subject         *string
	BillingAddress  **models.Address
	ShippingAddress **models.Address
}

func (s *CustomersService) Create(ctx context.Context, parameters CreateCustomerParameters) (*models.Customer, models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if parameters.Surname == "" {
		validation["surname"] = "Surname is required"
	}

	if parameters.Phone == "" {
		validation["phone"] = "Phone number is required"
	}

	if parameters.Email == "" {
		validation["email"] = "Email address is required"
	}

	if parameters.BillingAddress != nil {
		validateAddress("billingAddress", parameters.BillingAddress, validation)
	}

	if parameters.ShippingAddress != nil {
		validateAddress("shippingAddress", parameters.ShippingAddress, validation)
	}

	if parameters.Subject != nil {
		customer, err := s.repository.GetCustomerBySubject(ctx, *parameters.Subject)

		if err != nil && !errors.Is(err, repository.ErrNoRows) {
			return nil, nil, err
		}

		if customer != nil {
			validation["subject"] = "Subject already in use"
		}
	}

	if len(validation) > 0 {
		return nil, validation, nil
	}

	var model = &models.Customer{
		ID:              uuid.New(),
		Name:            parameters.Name,
		Surname:         parameters.Surname,
		Email:           parameters.Email,
		Phone:           parameters.Phone,
		Subject:         parameters.Subject,
		BillingAddress:  parameters.BillingAddress,
		ShippingAddress: parameters.ShippingAddress,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.repository.CreateCustomer(ctx, model); err != nil {
		return nil, nil, err
	}

	return model, nil, nil
}

func (s *CustomersService) Update(ctx context.Context, model *models.Customer, parameters UpdateCustomerParameters) (models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name != nil && *parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if parameters.Surname != nil && *parameters.Surname == "" {
		validation["surname"] = "Surname is required"
	}

	if parameters.Phone != nil && *parameters.Phone == "" {
		validation["phone"] = "Phone number is required"
	}

	if parameters.Email != nil && *parameters.Email == "" {
		validation["email"] = "Email address is required"
	}

	if parameters.BillingAddress != nil && *parameters.BillingAddress != nil {
		validateAddress("billingAddress", *parameters.BillingAddress, validation)
	}

	if parameters.ShippingAddress != nil && *parameters.ShippingAddress != nil {
		validateAddress("shippingAddress", *parameters.ShippingAddress, validation)
	}

	if parameters.Subject != nil {
		if model.Subject != nil {
			validation["subject"] = "Subject cannot be changed once set"
		} else {
			customer, err := s.repository.GetCustomerBySubject(ctx, *parameters.Subject)

			if err != nil && !errors.Is(err, repository.ErrNoRows) {
				return nil, err
			}

			if customer != nil {
				validation["subject"] = "Subject already in use"
			}
		}
	}

	if len(validation) > 0 {
		return validation, nil
	}

	now := time.Now().UTC()

	if parameters.Name != nil {
		model.Name = *parameters.Name
	}

	if parameters.Surname != nil {
		model.Surname = *parameters.Surname
	}

	if parameters.Email != nil {
		model.Email = *parameters.Email
	}

	if parameters.Phone != nil {
		model.Phone = *parameters.Phone
	}

	model.Subject = parameters.Subject

	if parameters.BillingAddress != nil {
		model.BillingAddress = *parameters.BillingAddress
	}

	if parameters.ShippingAddress != nil {
		model.ShippingAddress = *parameters.ShippingAddress
	}

	model.UpdatedAt = &now

	if err := s.repository.UpdateCustomer(ctx, model); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *CustomersService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteCustomer(ctx, id)
}

