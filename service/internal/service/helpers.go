package service

import (
	"fmt"
	"time"

	"github.com/bobbysciacchitano/thepartyline/internal/models"
)

// validateHireDates parses and validates hireStartDate and hireEndDate strings.
// Either pointer may be nil, in which case that field is skipped entirely.
// Validation errors are written into v. The parsed times are returned; callers
// must check v for errors before using them.
func validateHireDates(rawStart, rawEnd *string, minDays, maxDays int, v models.Validation) (hireStartDate, hireEndDate time.Time) {
	if rawStart != nil {
		if t, err := time.Parse(time.DateOnly, *rawStart); err != nil {
			v["hireStartDate"] = "Hire start date must be in YYYY-MM-DD format"
		} else {
			hireStartDate = t
		}
	}

	if rawEnd != nil {
		if t, err := time.Parse(time.DateOnly, *rawEnd); err != nil {
			v["hireEndDate"] = "Hire end date must be in YYYY-MM-DD format"
		} else {
			hireEndDate = t
		}
	}

	minStartDate := time.Now().UTC().Truncate(24 * time.Hour).AddDate(0, 0, minDays)

	if rawStart != nil {
		if _, ok := v["hireStartDate"]; !ok {
			if hireStartDate.Before(minStartDate) {
				v["hireStartDate"] = fmt.Sprintf("Hire start date must be at least %d days from today", minDays)
			}
		}
	}

	if rawEnd != nil && rawStart != nil {
		if _, ok := v["hireEndDate"]; !ok {
			if hireEndDate.Before(hireStartDate) {
				v["hireEndDate"] = "Hire end date cannot be before start date"
			} else if int(hireEndDate.Sub(hireStartDate)/(24*time.Hour)) >= maxDays {
				v["hireEndDate"] = fmt.Sprintf("Hire duration cannot exceed %d days", maxDays)
			}
		}
	}

	return hireStartDate, hireEndDate
}

// parseTimestamp parses an RFC3339 string pointer into a *time.Time.
// If raw is nil the field is skipped. Parse errors are written into v.
func parseTimestamp(raw *string, field string, v models.Validation) *time.Time {
	if raw == nil {
		return nil
	}
	t, err := time.Parse(time.RFC3339, *raw)
	if err != nil {
		v[field] = field + " must be in RFC3339 format"
		return nil
	}
	return &t
}

func applyProduct(model *models.Reservation, variant *models.ProductVariant, product *models.Product) {
	model.Price = product.Price
	model.PriceAdditional = product.PriceAdditional
	model.Total = product.Price + product.PriceAdditional
	model.ProductNameSnapshot = &product.Name
	model.ProductVariantNameSnapshot = &variant.Name
}

func validateAddress(prefix string, a *models.Address, v models.Validation) {
	if a.Line1 == "" {
		v[prefix+".line1"] = "Line 1 is required"
	}
	if a.City == "" {
		v[prefix+".city"] = "City is required"
	}
	if a.State == "" {
		v[prefix+".state"] = "State is required"
	}
	if a.PostalCode == "" {
		v[prefix+".postalCode"] = "Postal code is required"
	}
	if a.Country == "" {
		v[prefix+".country"] = "Country is required"
	}
}
