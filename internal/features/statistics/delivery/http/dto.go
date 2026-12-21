package http

import (
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

type searchStatisticsRequest struct {
	UserIDs []string `json:"user_ids" validate:"min=1,max=100" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	From    string   `json:"from" format:"date" example:"2026-12-01"`
	To      string   `json:"to" format:"date" example:"2026-12-20"`
} // @name SearchStatisticsRequest

func (r searchStatisticsRequest) BuildDomain() (domain.StatisticsFilter, error) {
	var v domain.Validation
	userIDs := parseStatisticsUserIDs(r.UserIDs, &v)
	from := parseStatisticsDate(r.From, "from", &v)
	to := parseStatisticsDate(r.To, "to", &v)
	if err := v.Err(); err != nil {
		return domain.StatisticsFilter{}, err
	}

	return domain.StatisticsFilter{UserIDs: userIDs, From: from, To: to}, nil
}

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
