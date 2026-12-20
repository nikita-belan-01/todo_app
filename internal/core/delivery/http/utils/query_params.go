package utils

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

var ErrInvalidQueryParam = errors.New("invalid query parameter")

const (
	pageQueryKey   = "page"
	limitQueryKey  = "limit"
	offsetQueryKey = "offset"
)

func GetIntQueryParam(r *http.Request, key string, defaultValue int) (int, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return defaultValue, nil
	}

	value, err := strconv.Atoi(param)
	if err != nil {
		return 0, domain.NewAppError(
			domain.KindInvalidArgument,
			"invalid format, expected an integer",
			ErrInvalidQueryParam)
	}

	return value, nil
}

func GetDateQueryParam(r *http.Request, key string) (*time.Time, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return nil, nil
	}

	value, err := time.ParseInLocation(time.DateOnly, param, time.Local)
	if err != nil {
		return nil, domain.NewAppError(
			domain.KindInvalidArgument,
			"invalid format, expected a date",
			ErrInvalidQueryParam)
	}

	return &value, nil
}

func GetUUIDQueryParam(r *http.Request, key string) (*uuid.UUID, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return nil, nil
	}

	value, err := uuid.Parse(param)
	if err != nil {
		return nil, domain.NewAppError(
			domain.KindInvalidArgument,
			"invalid format, expected a uuid",
			ErrInvalidQueryParam)
	}

	return &value, nil
}

func GetPagination(r *http.Request) (domain.Pagination, error) {
	var v domain.Validation

	pagination := domain.Pagination{Page: domain.PageDefaultValue}
	if r.URL.Query().Has(offsetQueryKey) {
		offset, err := GetIntQueryParam(r, offsetQueryKey, 0)
		v.Add(offsetQueryKey, err)
		pagination.Offset = &offset
	} else {
		page, err := GetIntQueryParam(r, pageQueryKey, domain.PageDefaultValue)
		v.Add(pageQueryKey, err)
		pagination.Page = page
	}

	limit, err := GetIntQueryParam(r, limitQueryKey, domain.LimitDefaultValue)
	v.Add(limitQueryKey, err)
	pagination.Limit = limit

	if err := v.Err(); err != nil {
		return domain.Pagination{}, err
	}

	return pagination, nil
}

func RejectQueryParams(r *http.Request, message string) error {
	if r.URL.RawQuery != "" {
		return domain.NewAppError(
			domain.KindInvalidArgument,
			message,
			domain.ErrInvalidArgument)
	}

	return nil
}
