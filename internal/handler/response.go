package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/middleware"
	"quickfs/internal/model"
)

func RespondError(c *gin.Context, err *model.AppError) {
	requestID := middleware.GetRequestID(c)

	middleware.Logger.Error("request error",
		zap.Int("http_status", err.HTTPStatusCode),
		zap.Int("business_code", err.BusinessCode),
		zap.String("message", err.Message),
		zap.String("request_id", requestID),
		zap.String("path", c.Request.URL.Path),
	)

	c.JSON(err.HTTPStatusCode, model.StandardResponse{
		Error: &model.ErrorDetail{
			Code:    err.BusinessCode,
			Message: err.Message,
		},
	})
}

func RespondSuccess(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, model.StandardResponse{
		Data: data,
	})
}

func RespondBadRequest(c *gin.Context, message string) {
	RespondError(c, &model.AppError{
		HTTPStatusCode: http.StatusBadRequest,
		BusinessCode:   1001,
		Message:        message,
	})
}

func RespondNotFound(c *gin.Context, message string) {
	RespondError(c, &model.AppError{
		HTTPStatusCode: http.StatusNotFound,
		BusinessCode:   1002,
		Message:        message,
	})
}

func RespondServerError(c *gin.Context, message string) {
	RespondError(c, &model.AppError{
		HTTPStatusCode: http.StatusInternalServerError,
		BusinessCode:   1003,
		Message:        message,
	})
}
