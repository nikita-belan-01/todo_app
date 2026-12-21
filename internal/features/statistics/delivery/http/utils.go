package http

import (
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func parseStatisticsDate(value, field string, v *domain.Validation) *time.Time {
	if value == "" {
		return nil
	}
	date, err := time.ParseInLocation(time.DateOnly, value, time.Local)
	if err != nil {
		v.AddWithCause(field, domain.ErrInvalidDateRange, "invalid format, expected a date in YYYY-MM-DD format")
		return nil
	}
	return &date
}

func parseStatisticsUserIDs(values []string, v *domain.Validation) uuid.UUIDs {
	if values == nil {
		return nil
	}

	if len(values) > domain.UserIDsMaxCount {
		v.AddWithCause("user_ids", domain.ErrTooManyUserIDs, "must contain at most %d ids, got %d", domain.UserIDsMaxCount, len(values))
		return nil
	}

	ids := make(uuid.UUIDs, 0, len(values))
	for i, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			v.AddWithCause("user_ids", domain.ErrInvalidUUID, "expected a UUID at index %d", i)
			return nil
		}
		ids = append(ids, id)
	}
	return ids
}
