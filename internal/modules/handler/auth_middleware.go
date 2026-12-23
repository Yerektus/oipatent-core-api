package handler

import (
	"net/http"
	"server/internal/modules/service"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const (
	authorizationHeader = "Authorization"
	userCtx             = "userId"
	roleCtx             = "role"
)

func (h *Handler) UserIdentity(c *gin.Context) {
	op := "handler.auth_middleware.userIdentity"

	log := logrus.WithField("op", op)

	header := c.GetHeader(authorizationHeader)
	if header == "" {
		log.Info("empty auth header")
		NewErrorResponse(c, http.StatusUnauthorized, "empty auth header")
		return
	}

	headerParts := strings.Split(header, " ")
	if len(headerParts) != 2 || !strings.EqualFold(headerParts[0], "Bearer") || headerParts[1] == "" {
		log.Info("invalid auth header")
		NewErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	claims, err := h.Services.ParseAccessToken(headerParts[1])
	if err != nil {
		log.Info(err.Error())
		NewErrorResponse(c, http.StatusUnauthorized, "invalid token")
		return
	}

	c.Set(userCtx, claims.UserId)
	c.Set(roleCtx, claims.Role)
}

func getRequester(c *gin.Context) (service.Requester, bool) {
	userId, ok := c.Get(userCtx)
	if !ok {
		return service.Requester{}, false
	}
	id, ok := userId.(string)
	if !ok || id == "" {
		return service.Requester{}, false
	}

	role, _ := c.Get(roleCtx)
	roleStr, _ := role.(string)

	return service.Requester{UserId: id, Role: roleStr}, true
}
