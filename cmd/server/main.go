package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TulasiPrasad-25/go-user-age-api/config"
	"github.com/TulasiPrasad-25/go-user-age-api/db/sqlc"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/handler"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/logger"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/middleware"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/models"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/repository"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/routes"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				code = fiberErr.Code
			}
			return c.Status(code).JSON(models.ErrorResponse{Error: http.StatusText(code)})
		},
	})

	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(log))

	queries := sqlc.New(pool)
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo, log)
	userHandler := handler.NewUserHandler(userService, log)
	routes.Register(app, userHandler)

	go func() {
		address := fmt.Sprintf(":%s", cfg.ServerPort)
		log.Info("server listening", zap.String("address", address))
		if err := app.Listen(address); err != nil {
			log.Fatal("server stopped unexpectedly", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Error("server shutdown failed", zap.Error(err))
	}
}
