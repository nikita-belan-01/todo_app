package response

import "github.com/nikita-belan-01/todo_app/internal/core/domain"

type Problem struct {
	Field   string `json:"field,omitempty" example:"name"`
	Message string `json:"message" validate:"required" example:"length must be between 3 and 100 characters"`
} // @name Problem

type ErrorResponse struct {
	Message  string    `json:"message" validate:"required" example:"name: length must be between 3 and 100 characters"`
	Problems []Problem `json:"errors,omitempty"`
} // @name ErrorResponse

func buildProblems(problems []domain.Problem) []Problem {
	if len(problems) == 0 {
		return nil
	}

	result := make([]Problem, 0, len(problems))
	for _, p := range problems {
		result = append(result, Problem{Field: p.Field, Message: p.Message})
	}

	return result
}
