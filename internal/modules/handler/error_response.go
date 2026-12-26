package handler

import (
	"errors"
	"net/http"
	"server/internal/common/errs"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type errorResponse struct {
	Message string
}

func NewErrorResponse(c *gin.Context, statusCode int, message string) {
	c.AbortWithStatusJSON(statusCode, errorResponse{message})
}

func handleError(c *gin.Context, log *logrus.Entry, err error) {
	switch {
	case errors.Is(err, errs.ErrInvalidCredentials):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusUnauthorized, errs.ErrInvalidCredentials.Error())
	case errors.Is(err, errs.ErrNotFound):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusNotFound, "not found")
	case errors.Is(err, errs.ErrAlreadyExists):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusConflict, "already exists")
	case errors.Is(err, errs.ErrInvalidInput):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusBadRequest, "invalid input")
	case errors.Is(err, errs.ErrInvalidToken):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusUnauthorized, "invalid token")
	case errors.Is(err, errs.ErrInvalidStatusTransition), errors.Is(err, errs.ErrNotEditable):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusConflict, err.Error())
	case errors.Is(err, errs.ErrCommentRequired):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, errs.ErrForbidden):
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusForbidden, "forbidden")
	default:
		log.Error(err.Error())
		NewErrorResponse(c, http.StatusInternalServerError, "internal server error")
	}
}
