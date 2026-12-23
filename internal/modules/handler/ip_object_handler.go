package handler

import (
	"net/http"
	"server/internal/common/dto"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createIpObject(c *gin.Context) {
	op := "handler.ip_object.handler.createIpObject"

	log := logrus.WithField("op", op)

	requester, ok := getRequester(c)
	if !ok {
		log.Error("user id is missing in context")
		NewErrorResponse(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input dto.CreateIpObjectDto
	if err := c.ShouldBindJSON(&input); err != nil {
		log.Infof("request body error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.Validator.Struct(input); err != nil {
		log.Infof("validate error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	ipObject, err := h.Services.CreateIpObject(c.Request.Context(), requester.UserId, input)
	if err != nil {
		handleError(c, log, err)
		return
	}

	log.Infof("ip object created by id: %s", ipObject.Id)

	Response(c, gin.H{
		"ip_object": ipObject,
	})
}

func (h *Handler) getIpObjectByUserId(c *gin.Context) {
	op := "handler.ip_object.handler.getIpObjectByUserId"

	log := logrus.WithField("op", op)

	requester, ok := getRequester(c)
	if !ok {
		log.Error("user id is missing in context")
		NewErrorResponse(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	userId := c.Param("id")

	ipObjects, err := h.Services.GetIpObjectsByUserId(c.Request.Context(), requester, userId)
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"ip_objects": ipObjects,
	})
}

func (h *Handler) getIpObjectById(c *gin.Context) {
	op := "handler.ip_object.handler.getIpObjectById"

	log := logrus.WithField("op", op)

	requester, ok := getRequester(c)
	if !ok {
		log.Error("user id is missing in context")
		NewErrorResponse(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	ipObjectId := c.Param("id")

	ipObject, err := h.Services.GetIpObjectsById(c.Request.Context(), requester, ipObjectId)
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"ip_object": ipObject,
	})
}
