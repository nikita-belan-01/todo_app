package domain

import (
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/pkg/validator"
)

func validateUserIDs(v *Validation, ids uuid.UUIDs) {
	if ids == nil {
		return
	}

	switch {
	case len(ids) == 0:
		v.AddWithCause("user_ids", ErrEmptyUserIDs, "must not be empty")
	case len(ids) > UserIDsMaxCount:
		v.AddWithCause("user_ids", ErrTooManyUserIDs, "must contain at most %d ids, got %d", UserIDsMaxCount, len(ids))
	}

	if slices.Contains(ids, uuid.Nil) {
		v.AddWithCause("user_ids", ErrUserIDIsNull, "must not contain an empty id")
	}
}

type User struct {
	ID          uuid.UUID
	Version     int
	Name        string
	Surname     string
	PhoneNumber string
	CreatedAt   time.Time
}

func (u User) Validate() error {
	var v Validation

	v.Add("name", validator.ValidateLen(u.Name, NameMinLen, NameMaxLen))
	v.Add("surname", validator.ValidateLen(u.Surname, SurnameMinLen, SurnameMaxLen))
	v.Add("phone_number", validator.ValidatePhoneNumber(u.PhoneNumber))

	return v.Err()
}

type UserNullable struct {
	Version     int
	Name        Nullable[string]
	Surname     Nullable[string]
	PhoneNumber Nullable[string]
}

func (u UserNullable) Validate() error {
	var v Validation

	if u.Version < 1 {
		v.AddWithCause("version", ErrVersionRequired, "is required and must be greater than 0")
	}

	if !u.Name.Set && !u.Surname.Set && !u.PhoneNumber.Set {
		v.AddWithCause("", ErrEmptyPatch, "patch must contain at least one field")
		return v.Err()
	}

	v.AddNullableLen("name", u.Name, NameMinLen, NameMaxLen)
	v.AddNullableLen("surname", u.Surname, SurnameMinLen, SurnameMaxLen)
	v.AddNullableFunc("phone_number", u.PhoneNumber, validator.ValidatePhoneNumber)

	return v.Err()
}

func (u User) WithPatch(patch *UserNullable) (*User, bool) {
	u.Version = patch.Version
	changed := applyNotNull(&u.Name, patch.Name)
	changed = applyNotNull(&u.Surname, patch.Surname) || changed
	changed = applyNotNull(&u.PhoneNumber, patch.PhoneNumber) || changed

	return &u, changed
}
