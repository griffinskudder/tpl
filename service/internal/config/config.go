package config

import (
	"os"
	"strconv"
)

// Config holds application-level configuration loaded from environment variables.
type Config struct {
	// MaxReservationDays is the maximum number of days a single hire period may span.
	// Set via MAX_RESERVATION_DAYS (default: 30).
	MaxReservationDays int

	// MinDaysBeforeReservation is the minimum number of days between today and the
	// hire start date. Reservations with a start date closer than this are rejected.
	// Set via MIN_DAYS_BEFORE_RESERVATION (default: 1).
	MinDaysBeforeReservation int

	// MinHireDays is the minimum number of days a hire period must span (inclusive).
	// Set via MIN_HIRE_DAYS (default: 1).
	MinHireDays int

	// DraftExpiryHours is the number of hours after which an unsubmitted draft
	// reservation is automatically deleted. 0 disables expiry.
	// Set via DRAFT_EXPIRY_HOURS (default: 0).
	DraftExpiryHours int
}

func Load() Config {
	return Config{
		MaxReservationDays:       envInt("MAX_RESERVATION_DAYS", 10),
		MinDaysBeforeReservation: envInt("MIN_DAYS_BEFORE_RESERVATION", 30),
		MinHireDays:              envInt("MIN_HIRE_DAYS", 1),
		DraftExpiryHours:         envInt("DRAFT_EXPIRY_HOURS", 24),
	}
}

func envInt(key string, defaultVal int) int {
	s := os.Getenv(key)

	if s == "" {
		return defaultVal
	}

	v, err := strconv.Atoi(s)

	if err != nil {
		return defaultVal
	}

	return v
}
