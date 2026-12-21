package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/request"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/utils"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     Search task statistics
// @Description Aggregates tasks created within [from, to], both dates inclusive, in the server time zone.
// @Description Without filters, all tasks of all users are counted. The body may be omitted. Query parameters are rejected.
// @Description tasks_completed_rate is a percentage and is null when no tasks match.
// @Description tasks_average_completion_time is a Go duration string and is null when no tasks are completed.
// @Tags        statistics
// @Accept      json
// @Produce     json
// @Param       request body     searchStatisticsRequest false "User and date filters"
// @Success     200     {object} statisticsResponse     "Statistics"
// @Failure     400     {object} response.ErrorResponse "Invalid filter parameters"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /statistics/search [post]
func (h StatisticsHTTPHandler) SearchStatistics(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke SearchStatistics handler")

	if err := utils.RejectQueryParams(r, "search parameters must be passed in the request body"); err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	statisticsFilter, err := request.DecodeOptional[searchStatisticsRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode statistics search request: %w", err))
		return
	}

	data, err := h.statisticsService.GetStatistics(ctx, &statisticsFilter)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("get statistics: %w", err))
		return
	}

	responseHandler.JSONResponse(buildStatisticsResponse(data), http.StatusOK)
}
