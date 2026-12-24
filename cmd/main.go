package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"server/internal/common/lib/validator"
	"server/internal/config"
	"server/internal/modules/handler"
	"server/internal/modules/repository"
	"server/internal/modules/service"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

const (
	envProd = "prod"

	shutdownTimeout = 10 * time.Second
)

func main() {
	cfg := config.MustLoad()

	setupLogger(cfg.Env)

	logrus.Debugf("config loaded: env=%s, address=%s", cfg.Env, cfg.Address)

	db, err := repository.NewPostgresDB(&repository.Config{
		Host:            cfg.Database.Host,
		Username:        cfg.Database.Username,
		Password:        cfg.Database.Password,
		Port:            cfg.Database.Port,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		ConnMaxIdleTime: cfg.Database.ConnMaxIdleTime,
	})

	if err != nil {
		logrus.Fatalf("failed to initialize db: %s", err.Error())
	}

	logrus.Infof("initialize db on port: %s", cfg.Database.Port)

	v, err := validator.SetupValidator()
	if err != nil {
		logrus.Fatalf("failed to initialize validator: %s", err.Error())
	}

	repos := repository.NewRepository(db)
	services := service.NewService(&service.Deps{
		Repos: repos,
		Cfg:   cfg,
	})
	handlers := handler.NewHandler(&handler.Deps{
		Services:  services,
		Validator: v,
		Cfg:       cfg,
		DB:        db,
	})

	router, err := handlers.InitRoutes()
	if err != nil {
		logrus.Fatalf("failed to initialize routes: %s", err.Error())
	}

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	logrus.Infof("server started on %s", cfg.Address)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	select {
	case <-quit:
	case err := <-serverErr:
		logrus.Errorf("server error: %s", err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Errorf("error occurred on server shutting down: %s", err.Error())
	}

	if err := db.Close(); err != nil {
		logrus.Errorf("error occurred on db connection close: %s", err.Error())
	}

	logrus.Info("server stopped")
}

func setupLogger(env string) {
	switch env {
	case envProd:
		logrus.SetLevel(logrus.InfoLevel)
		logrus.SetFormatter(&logrus.JSONFormatter{})
	default:
		logrus.SetLevel(logrus.DebugLevel)
		logrus.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}
}
