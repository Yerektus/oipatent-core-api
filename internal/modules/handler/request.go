package handler

import (
	"net/http"
	"server/internal/modules/service"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) bindJSON(c *gin.Context, log *logrus.Entry, input any) bool {
	if err := c.ShouldBindJSON(input); err != nil {
		log.Infof("request body error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, "invalid request body")
		return false
	}

	if err := h.Validator.Struct(input); err != nil {
		log.Infof("validate error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return false
	}

	return true
}

func (h *Handler) requireRequester(c *gin.Context, log *logrus.Entry) (service.Requester, bool) {
	requester, ok := getRequester(c)
	if !ok {
		log.Error("user id is missing in context")
		NewErrorResponse(c, http.StatusUnauthorized, "unauthorized")
		return service.Requester{}, false
	}

	return requester, true
}

func (h *Handler) bindQuery(c *gin.Context, log *logrus.Entry, query any) bool {
	if err := c.ShouldBindQuery(query); err != nil {
		log.Infof("query error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, "invalid query parameters")
		return false
	}

	if err := h.Validator.Struct(query); err != nil {
		log.Infof("validate error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return false
	}

	return true
}
