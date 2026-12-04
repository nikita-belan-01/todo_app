package http

import (
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

type statisticsResponse struct {
	TasksCreated               int      `json:"tasks_created" example:"10"`
	TasksCompleted             int      `json:"tasks_completed" example:"4"`
	TasksCompletedRate         *float64 `json:"tasks_completed_rate" example:"40" extensions:"x-nullable"`
	TasksAverageCompletionTime *string  `json:"tasks_average_completion_time" example:"2h30m0s" extensions:"x-nullable"`
} // @name StatisticsResponse

func buildStatisticsResponse(statistics *domain.Statistics) statisticsResponse {
	response := statisticsResponse{
		TasksCreated:       statistics.TasksCreated,
		TasksCompleted:     statistics.TasksCompleted,
		TasksCompletedRate: statistics.TasksCompletedRate}

	if statistics.TasksAverageCompletionTime != nil {
		averageCompletionTime := statistics.TasksAverageCompletionTime.String()
		response.TasksAverageCompletionTime = &averageCompletionTime
	}

	return response
}
