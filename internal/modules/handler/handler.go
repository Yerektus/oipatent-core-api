package handler

import (
	"context"
	"server/internal/config"
	"server/internal/modules/service"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	Services       *service.Service
	Validator      *validator.Validate
	db             Pinger
	cookie         config.Cookie
	allowedOrigins []string
	trustedProxies []string
	requestTimeout time.Duration
	rateLimit      config.RateLimit
}

type Deps struct {
	Services  *service.Service
	Validator *validator.Validate
	Cfg       *config.Config
	DB        Pinger
}

func NewHandler(deps *Deps) *Handler {
	return &Handler{
		Services:       deps.Services,
		Validator:      deps.Validator,
		db:             deps.DB,
		cookie:         deps.Cfg.Cookie,
		allowedOrigins: deps.Cfg.CORS.AllowedOrigins,
		trustedProxies: deps.Cfg.HTTPServer.TrustedProxies,
		requestTimeout: deps.Cfg.HTTPServer.Timeout,
		rateLimit:      deps.Cfg.RateLimit,
	}
}

func (h *Handler) InitRoutes() (*gin.Engine, error) {
	router := gin.New()

	if err := router.SetTrustedProxies(h.trustedProxies); err != nil {
		return nil, err
	}

	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(h.timeout)

	router.Use(cors.New(cors.Config{
		AllowOrigins:     h.allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "Origin", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.GET("/health", h.health)
	router.GET("/swagger", h.swaggerUI)
	router.GET("/swagger/openapi.yaml", h.openAPISpec)

	auth := router.Group("/auth")
	auth.Use(rateLimit(h.rateLimit.AuthRequestsPerMinute, h.rateLimit.AuthBurst))
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
		auth.POST("/refresh", h.refresh)
		auth.POST("/logout", h.logout)
	}

	profile := router.Group("/")
	profile.Use(h.UserIdentity)
	profile.GET("/me", h.me)

	ipObject := router.Group("/ip-objects")
	{
		ipObject.Use(h.UserIdentity)
		ipObject.POST("", h.createIpObject)
		ipObject.GET("", h.listIpObjects)
		ipObject.GET("/user/:id", h.getIpObjectByUserId)
		ipObject.GET("/:id", h.getIpObjectById)
		ipObject.PATCH("/:id", h.updateIpObject)
		ipObject.DELETE("/:id", h.deleteIpObject)
		ipObject.POST("/:id/status", h.changeIpObjectStatus)
		ipObject.GET("/:id/history", h.getIpObjectStatusHistory)
	}

	return router, nil
}

func (h *Handler) timeout(c *gin.Context) {
	if h.requestTimeout <= 0 {
		c.Next()
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), h.requestTimeout)
	defer cancel()

	c.Request = c.Request.WithContext(ctx)
	c.Next()
}
