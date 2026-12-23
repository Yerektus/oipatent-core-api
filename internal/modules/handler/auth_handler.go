package handler

import (
	"errors"
	"net/http"
	"server/internal/common/dto"
	"server/internal/common/errs"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) signUp(c *gin.Context) {
	op := "handler.auth_handler.singUp"

	log := logrus.WithField("op", op)

	var input dto.SignUpDto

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

	user, err := h.Services.CreateUser(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, errs.ErrAlreadyExists) {
			log.Info(err.Error())
			NewErrorResponse(c, http.StatusConflict, "user with this username or email already exists")
			return
		}
		handleError(c, log, err)
		return
	}

	log.Infof("user added: %s", user.Id)

	h.issueTokens(c, log, user)
}

func (h *Handler) signIn(c *gin.Context) {
	op := "handler.auth_handler.singIn"

	log := logrus.WithField("op", op)

	var input dto.SignInDto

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

	user, err := h.Services.GetUserByUsernameAndPassword(c.Request.Context(), input.Username, input.Password)
	if err != nil {
		handleError(c, log.WithField("username", input.Username), err)
		return
	}

	h.issueTokens(c, log, user)
}

func (h *Handler) refresh(c *gin.Context) {
	op := "handler.auth_handler.refresh"

	log := logrus.WithField("op", op)

	value, err := c.Cookie(refreshTokenCookie)
	if err != nil {
		log.Infof("get token error: %s", err.Error())
		NewErrorResponse(c, http.StatusUnauthorized, "refresh token is missing")
		return
	}

	user, tokens, err := h.Services.RefreshTokens(c.Request.Context(), value)
	if err != nil {
		if errors.Is(err, errs.ErrInvalidToken) {
			h.clearRefreshCookie(c)
		}
		handleError(c, log, err)
		return
	}

	h.respondWithTokens(c, user, tokens)
}

func (h *Handler) logout(c *gin.Context) {
	op := "handler.auth_handler.logout"

	log := logrus.WithField("op", op)

	if value, err := c.Cookie(refreshTokenCookie); err == nil {
		if err := h.Services.RevokeRefreshToken(c.Request.Context(), value); err != nil {
			if !errors.Is(err, errs.ErrInvalidToken) {
				handleError(c, log, err)
				return
			}
			log.Info(err.Error())
		}
	}

	h.clearRefreshCookie(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	op := "handler.auth_handler.me"

	log := logrus.WithField("op", op)

	requester, ok := getRequester(c)
	if !ok {
		log.Error("user id is missing in context")
		NewErrorResponse(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.Services.GetUserById(c.Request.Context(), requester.UserId)
	if err != nil {
		handleError(c, log, err)
		return
	}

	Response(c, gin.H{
		"user": user,
	})
}
