package handler

import (
	"errors"
	"strconv"

	"github.com/TulasiPrasad-25/go-user-age-api/internal/models"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/repository"
	"github.com/TulasiPrasad-25/go-user-age-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

func NewUserHandler(service *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		logger:   logger,
	}
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := h.validate.Struct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "name and dob are required; dob must use YYYY-MM-DD")
	}
	user, err := h.service.Create(c.Context(), req)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(user)
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}
	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.JSON(user)
}

func (h *UserHandler) List(c *fiber.Ctx) error {
	page := parseQueryInt(c, "page", 1)
	limit := parseQueryInt(c, "limit", 20)
	users, err := h.service.List(c.Context(), page, limit)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.JSON(users)
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}
	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := h.validate.Struct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "name and dob are required; dob must use YYYY-MM-DD")
	}
	user, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.JSON(user)
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "id must be a positive integer")
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleServiceError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		return respondError(c, fiber.StatusNotFound, "user not found")
	case errors.Is(err, service.ErrDOBInFuture):
		return respondError(c, fiber.StatusBadRequest, "dob cannot be in the future")
	default:
		h.logger.Error("request failed", zap.Error(err))
		return respondError(c, fiber.StatusInternalServerError, "internal server error")
	}
}

func parseID(c *fiber.Ctx) (int32, error) {
	value, err := strconv.Atoi(c.Params("id"))
	if err != nil || value <= 0 {
		return 0, errors.New("invalid id")
	}
	return int32(value), nil
}

func parseQueryInt(c *fiber.Ctx, key string, fallback int32) int32 {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return fallback
	}
	return int32(value)
}

func respondError(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(models.ErrorResponse{Error: message})
}
