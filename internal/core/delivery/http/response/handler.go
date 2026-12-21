package response

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(log *logger.Logger, rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h HTTPResponseHandler) HTMLResponse(file domain.File) {
	h.rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.rw.WriteHeader(http.StatusOK)

	if _, err := h.rw.Write(file.Content); err != nil {
		h.log.Error("write HTML response", logger.ErrorField(err))
	}
}

func (h HTTPResponseHandler) JSONResponse(responseBody any, statusCode int) {
	if responseBody == nil || statusCode == http.StatusNoContent {
		h.rw.WriteHeader(statusCode)
		return
	}

	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("write HTTP response", logger.ErrorField(err))
	}
}

func (h HTTPResponseHandler) PanicResponse(p any, msg string) {
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, logger.ErrorField(err))

	h.errorResponse(http.StatusInternalServerError, msg, nil)
}

func (h HTTPResponseHandler) ErrorResponse(err error) {
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, context.Canceled):
		h.log.Debug("request canceled by client", logger.ErrorField(err))
		h.errorResponse(statusClientClosedRequest, "client closed request", nil)
		return
	case errors.Is(err, context.DeadlineExceeded):
		err = domain.NewAppError(domain.KindUnavailable, "request timed out", err)
	}

	statusCode, ok := statusByKind[domain.KindOf(err)]
	if !ok {
		statusCode = http.StatusInternalServerError
	}

	msg := "internal server error"

	var problems []domain.Problem

	var appErr *domain.AppError
	if errors.As(err, &appErr) && statusCode != http.StatusInternalServerError {
		msg = appErr.Message()
		problems = appErr.Problems()
	}

	var logFunc func(string, ...zap.Field)
	switch {
	case statusCode == http.StatusNotFound:
		logFunc = h.log.Debug
	case statusCode >= http.StatusBadRequest &&
		statusCode < http.StatusInternalServerError:
		logFunc = h.log.Warn
	default:
		logFunc = h.log.Error
	}

	logFunc(msg, logger.ErrorField(err))

	h.errorResponse(statusCode, msg, problems)
}

func (h HTTPResponseHandler) CreatedResponse(location string, responseBody any) {
	h.rw.Header().Set("Location", location)

	h.JSONResponse(responseBody, http.StatusCreated)
}
