package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     Get task statistics
// @Description Aggregates tasks created within [from, to], both dates inclusive, in the server time zone.
// @Description Without filters, all tasks of all users are counted.
// @Description tasks_completed_rate is a percentage and is null when no tasks match.
// @Description tasks_average_completion_time is a Go duration string and is null when no tasks are completed.
// @Tags        statistics
// @Produce     json
// @Param       user_id query    string                 false "Count only tasks of this user" Format(uuid)
// @Param       from    query    string                 false "Interval start, YYYY-MM-DD"    Format(date)
// @Param       to      query    string                 false "Interval end, YYYY-MM-DD"      Format(date)
// @Success     200     {object} statisticsResponse     "Statistics"
// @Failure     400     {object} response.ErrorResponse "Invalid filter parameters"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /statistics [get]
func (h StatisticsHTTPHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke GetStatistics handler")

	statisticsFilter, err := getStatisticsFilter(r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("statistics filter: %w", err))
		return
	}

	data, err := h.statisticsService.GetStatistics(ctx, statisticsFilter)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("get statistics: %w", err))
		return
	}

	responseHandler.JSONResponse(buildStatisticsResponse(data), http.StatusOK)
}
