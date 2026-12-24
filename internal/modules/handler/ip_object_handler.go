package handler

import (
	"net/http"
	"server/internal/common/dto"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) createIpObject(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.createIpObject")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var input dto.CreateIpObjectDto
	if !h.bindJSON(c, log, &input) {
		return
	}

	ipObject, err := h.Services.CreateIpObject(c.Request.Context(), requester.UserId, input)
	if err != nil {
		handleError(c, log, err)
		return
	}

	log.Infof("ip object created by id: %s", ipObject.Id)

	ResponseWithStatus(c, http.StatusCreated, gin.H{
		"ip_object": ipObject,
	})
}

func (h *Handler) getIpObjectByUserId(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.getIpObjectByUserId")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var page dto.PaginationQuery
	if err := c.ShouldBindQuery(&page); err != nil {
		log.Infof("query error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, "invalid pagination parameters")
		return
	}
	if err := h.Validator.Struct(page); err != nil {
		log.Infof("validate error: %s", err.Error())
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.Services.GetIpObjectsByUserId(c.Request.Context(), requester, c.Param("id"), page)
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"ip_objects": result.IpObjects,
		"pagination": result.Pagination,
	})
}

func (h *Handler) getIpObjectById(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.getIpObjectById")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	ipObject, err := h.Services.GetIpObjectsById(c.Request.Context(), requester, c.Param("id"))
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"ip_object": ipObject,
	})
}

func (h *Handler) updateIpObject(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.updateIpObject")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var input dto.UpdateIpObjectDto
	if !h.bindJSON(c, log, &input) {
		return
	}
	if input.IsEmpty() {
		NewErrorResponse(c, http.StatusBadRequest, "no fields to update")
		return
	}

	ipObject, err := h.Services.UpdateIpObject(c.Request.Context(), requester, c.Param("id"), input)
	if err != nil {
		handleError(c, log, err)
		return
	}

	log.Infof("ip object updated: %s", ipObject.Id)

	Response(c, gin.H{
		"ip_object": ipObject,
	})
}

func (h *Handler) deleteIpObject(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.deleteIpObject")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	id := c.Param("id")
	if err := h.Services.DeleteIpObject(c.Request.Context(), requester, id); err != nil {
		handleError(c, log, err)
		return
	}

	log.Infof("ip object deleted: %s", id)

	c.Status(http.StatusNoContent)
}
