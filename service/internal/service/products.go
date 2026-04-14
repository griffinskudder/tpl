package service

import (
	"context"
	"errors"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
	"github.com/bobbysciacchitano/thepartyline/internal/repository"
	"github.com/google/uuid"
)

type ProductsService struct {
	repository repository.Repository
}

func NewProductsService(repository repository.Repository) *ProductsService {
	return &ProductsService{
		repository: repository,
	}
}

type CreateProductParameters struct {
	Name            string
	Price           int64
	PriceAdditional int64
}

type UpdateProductParameters struct {
	Name            *string
	Price           *int64
	PriceAdditional *int64
}

type CreateProductVariantParameters struct {
	Name      string
	ProductID uuid.UUID
}

type UpdateProductVariantParameters struct {
	Name *string
}

func (s *ProductsService) CreateProduct(ctx context.Context, parameters CreateProductParameters) (*models.Product, models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if parameters.Price < 0 {
		validation["price"] = "must be zero or greater"
	}

	if parameters.PriceAdditional < 0 {
		validation["priceAdditional"] = "must be zero or greater"
	}

	if len(validation) > 0 {
		return nil, validation, nil
	}

	var model = &models.Product{
		ID:              uuid.New(),
		Name:            parameters.Name,
		Price:           parameters.Price,
		PriceAdditional: parameters.PriceAdditional,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.repository.CreateProduct(ctx, model); err != nil {
		return nil, nil, err
	}

	return model, nil, nil
}

func (s *ProductsService) UpdateProduct(ctx context.Context, model *models.Product, parameters UpdateProductParameters) (models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name != nil && *parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if parameters.Price != nil && *parameters.Price < 0 {
		validation["price"] = "must be zero or greater"
	}

	if parameters.PriceAdditional != nil && *parameters.PriceAdditional < 0 {
		validation["priceAdditional"] = "must be zero or greater"
	}

	if len(validation) > 0 {
		return validation, nil
	}

	now := time.Now().UTC()

	if parameters.Name != nil {
		model.Name = *parameters.Name
	}

	if parameters.Price != nil {
		model.Price = *parameters.Price
	}

	if parameters.PriceAdditional != nil {
		model.PriceAdditional = *parameters.PriceAdditional
	}

	model.UpdatedAt = &now

	if err := s.repository.UpdateProduct(ctx, model); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *ProductsService) CreateProductVariant(ctx context.Context, parameters CreateProductVariantParameters) (*models.ProductVariant, models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if parameters.ProductID == uuid.Nil {
		validation["productId"] = "Product is required"
	} else {
		_, err := s.repository.GetProduct(ctx, parameters.ProductID)

		if err != nil {
			if errors.Is(err, repository.ErrNoRows) {
				validation["productId"] = "Product does not exist"
			} else {
				return nil, nil, err
			}
		}
	}

	if len(validation) > 0 {
		return nil, validation, nil
	}

	var model = &models.ProductVariant{
		ID:        uuid.New(),
		Name:      parameters.Name,
		ProductID: parameters.ProductID,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repository.CreateProductVariant(ctx, model); err != nil {
		return nil, nil, err
	}

	return model, nil, nil
}

func (s *ProductsService) UpdateProductVariant(ctx context.Context, model *models.ProductVariant, parameters UpdateProductVariantParameters) (models.Validation, error) {
	var validation = make(models.Validation)

	if parameters.Name != nil && *parameters.Name == "" {
		validation["name"] = "Name is required"
	}

	if len(validation) > 0 {
		return validation, nil
	}

	if parameters.Name != nil {
		model.Name = *parameters.Name
	}

	now := time.Now().UTC()
	model.UpdatedAt = &now

	if err := s.repository.UpdateProductVariant(ctx, model); err != nil {
		return nil, err
	}

	return nil, nil
}

func (s *ProductsService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteProduct(ctx, id)
}

func (s *ProductsService) DeleteProductVariant(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteProductVariant(ctx, id)
}
