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

func (h *Handler) listIpObjects(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.listIpObjects")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var query dto.IpObjectListQuery
	if !h.bindQuery(c, log, &query) {
		return
	}

	result, err := h.Services.ListIpObjects(c.Request.Context(), requester, query)
	if err != nil {
		handleError(c, log, err)
		return
	}

	respondWithPage(c, result)
}

func (h *Handler) getIpObjectByUserId(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.getIpObjectByUserId")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var query dto.IpObjectListQuery
	if !h.bindQuery(c, log, &query) {
		return
	}

	result, err := h.Services.GetIpObjectsByUserId(c.Request.Context(), requester, c.Param("id"), query)
	if err != nil {
		handleError(c, log, err)
		return
	}

	respondWithPage(c, result)
}

func respondWithPage(c *gin.Context, page *dto.IpObjectsPageDto) {
	Response(c, gin.H{
		"ip_objects": page.IpObjects,
		"pagination": page.Pagination,
	})
}

func (h *Handler) changeIpObjectStatus(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.changeIpObjectStatus")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	var input dto.ChangeIpObjectStatusDto
	if !h.bindJSON(c, log, &input) {
		return
	}

	ipObject, err := h.Services.ChangeIpObjectStatus(c.Request.Context(), requester, c.Param("id"), input)
	if err != nil {
		handleError(c, log, err)
		return
	}

	log.Infof("ip object %s moved to %s by %s", ipObject.Id, ipObject.Status, requester.UserId)

	Response(c, gin.H{
		"ip_object": ipObject,
	})
}

func (h *Handler) getIpObjectStatusHistory(c *gin.Context) {
	log := logrus.WithField("op", "handler.ip_object_handler.getIpObjectStatusHistory")

	requester, ok := h.requireRequester(c, log)
	if !ok {
		return
	}

	history, err := h.Services.GetIpObjectStatusHistory(c.Request.Context(), requester, c.Param("id"))
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"history": history,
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
