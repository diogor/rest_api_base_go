package handler

import (
	"github.com/diogor/rest_api_base_go/internal/dto"
	"github.com/diogor/rest_api_base_go/internal/exceptions"
	"github.com/diogor/rest_api_base_go/internal/services"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{AuthService: authService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.UserCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  "invalid_request",
		})
	}

	user, err := h.AuthService.CreateUser(c.Context(), req)
	if err != nil {
		status, response := exceptions.HandleError(err)
		return c.Status(status).JSON(response)
	}

	return c.Status(201).JSON(dto.UserCreateResponse{
		ID: user.ID.String(),
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.UserLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  "invalid_request",
		})
	}

	token, err := h.AuthService.AuthenticateUser(c.Context(), req)
	if err != nil {
		status, response := exceptions.HandleError(err)
		return c.Status(status).JSON(response)
	}

	return c.JSON(token)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req dto.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  "invalid_request",
		})
	}

	token, err := h.AuthService.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		status, response := exceptions.HandleError(err)
		return c.Status(status).JSON(response)
	}

	return c.JSON(token)
}

func (h *AuthHandler) Index(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return c.Status(401).JSON(exceptions.ErrorResponse{
			Error: "Unauthorized",
			Code:  exceptions.InvalidCredentialsError,
		})
	}

	user, err := h.AuthService.GetUserByID(c.Context(), userID.(string))
	if err != nil {
		status, response := exceptions.HandleError(err)
		return c.Status(status).JSON(response)
	}

	return c.JSON(user)
}
