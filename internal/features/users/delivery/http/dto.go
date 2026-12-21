package http

import (
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/types"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

type createUserRequest struct {
	Name        string `json:"name" example:"Ivan" minLength:"3" maxLength:"100"`
	Surname     string `json:"surname" example:"Ivanov" minLength:"3" maxLength:"100"`
	PhoneNumber string `json:"phone_number" example:"+79991234567" minLength:"10" maxLength:"15"`
} // @name CreateUserRequest

func (r createUserRequest) BuildDomain() (domain.User, error) {
	return domain.User{
		Name:        r.Name,
		Surname:     r.Surname,
		PhoneNumber: r.PhoneNumber,
	}, nil
}

type userResponse struct {
	ID          uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	Name        string    `json:"name" example:"Ivan"`
	Surname     string    `json:"surname" example:"Ivanov"`
	PhoneNumber string    `json:"phone_number" example:"+79991234567"`
	Version     int       `json:"version" example:"1"`
	CreatedAt   time.Time `json:"created_at" example:"2026-11-27T10:00:00Z"`
} // @name UserResponse

type userIDResponse struct {
	ID uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
} // @name UserIDResponse

type userPatchResponse struct {
	ID      uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	Version int       `json:"version" example:"2"`
} // @name UserPatchResponse

func buildUserResponse(user *domain.User) userResponse {
	return userResponse{
		ID:          user.ID,
		Name:        user.Name,
		Surname:     user.Surname,
		PhoneNumber: user.PhoneNumber,
		Version:     user.Version,
		CreatedAt:   user.CreatedAt,
	}
}

func buildUsersResponse(users []domain.User) []userResponse {
	response := make([]userResponse, 0, len(users))
	for _, user := range users {
		response = append(response, buildUserResponse(&user))
	}

	return response
}

type patchUserRequest struct {
	Version     int                    `json:"version" example:"1" minimum:"1"`
	Name        types.Nullable[string] `json:"name" swaggertype:"string" example:"Petr" minLength:"3" maxLength:"100"`
	Surname     types.Nullable[string] `json:"surname" swaggertype:"string" example:"Petrov" minLength:"3" maxLength:"100"`
	PhoneNumber types.Nullable[string] `json:"phone_number" swaggertype:"string" example:"+79997654321" minLength:"10" maxLength:"15"`
} // @name PatchUserRequest

func (r patchUserRequest) BuildDomain() (domain.UserNullable, error) {
	return domain.UserNullable{
		Version:     r.Version,
		Name:        r.Name.Nullable,
		Surname:     r.Surname.Nullable,
		PhoneNumber: r.PhoneNumber.Nullable,
	}, nil
}
