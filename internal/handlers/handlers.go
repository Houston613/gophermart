// Package handlers implements the HTTP API endpoints for the Gophermart system.
package handlers

import (
	"encoding/json"
	"errors"
	"gophermart/internal/middleware"
	"gophermart/internal/models"
	"gophermart/internal/repository"
	"gophermart/internal/service"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api/user")
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)

	auth := api.Group("", middleware.Auth(h.service))
	auth.POST("/orders", h.SubmitOrder)
	auth.GET("/orders", h.GetOrders)
	auth.GET("/balance", h.GetBalance)
	auth.POST("/balance/withdraw", h.Withdraw)
	auth.GET("/withdrawals", h.GetWithdrawals)
}

func (h *Handler) Register(c echo.Context) error {
	var req models.AuthRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.String(http.StatusBadRequest, "invalid request format")
	}

	if req.Login == "" || req.Password == "" {
		return c.String(http.StatusBadRequest, "login and password are required")
	}

	token, err := h.service.Register(c.Request().Context(), req.Login, req.Password)
	if err != nil {
		return c.String(http.StatusConflict, "login already taken or internal error")
	}

	c.Response().Header().Set("Authorization", "Bearer "+token)
	c.SetCookie(&http.Cookie{Name: "token", Value: token})
	return c.NoContent(http.StatusOK)
}

func (h *Handler) Login(c echo.Context) error {
	var req models.AuthRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.String(http.StatusBadRequest, "invalid request format")
	}

	token, err := h.service.Login(c.Request().Context(), req.Login, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return c.String(http.StatusUnauthorized, err.Error())
		}
		return c.String(http.StatusInternalServerError, "internal error")
	}

	c.Response().Header().Set("Authorization", "Bearer "+token)
	c.SetCookie(&http.Cookie{Name: "token", Value: token})
	return c.NoContent(http.StatusOK)
}

func (h *Handler) SubmitOrder(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.String(http.StatusUnauthorized, "unauthorized")
	}

	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.String(http.StatusBadRequest, "failed to read body")
	}
	orderNumber := string(body)

	err = h.service.SubmitOrder(c.Request().Context(), orderNumber, userID)
	if err != nil {
		if errors.Is(err, repository.ErrOrderAlreadyExistsSameUser) {
			return c.NoContent(http.StatusOK)
		} else if errors.Is(err, repository.ErrOrderAlreadyExistsOtherUser) {
			return c.String(http.StatusConflict, "order already exists for another user")
		} else if errors.Is(err, service.ErrInvalidOrderNumber) {
			return c.String(http.StatusUnprocessableEntity, "invalid order number")
		}
		return c.String(http.StatusInternalServerError, "internal error")
	}

	return c.NoContent(http.StatusAccepted)
}

func (h *Handler) GetOrders(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.String(http.StatusUnauthorized, "unauthorized")
	}

	orders, err := h.service.GetOrders(c.Request().Context(), userID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "internal error")
	}

	if len(orders) == 0 {
		return c.NoContent(http.StatusNoContent)
	}

	return c.JSON(http.StatusOK, orders)
}

func (h *Handler) GetBalance(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.String(http.StatusUnauthorized, "unauthorized")
	}

	balance, err := h.service.GetBalance(c.Request().Context(), userID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusOK, balance)
}

func (h *Handler) Withdraw(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.String(http.StatusUnauthorized, "unauthorized")
	}

	var req models.WithdrawRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.String(http.StatusBadRequest, "invalid request format")
	}

	err := h.service.Withdraw(c.Request().Context(), userID, req.Order, req.Sum)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientBalance) {
			return c.String(http.StatusPaymentRequired, "insufficient balance")
		} else if errors.Is(err, service.ErrInvalidOrderNumber) {
			return c.String(http.StatusUnprocessableEntity, "invalid order number")
		}
		return c.String(http.StatusInternalServerError, "internal error")
	}

	return c.NoContent(http.StatusOK)
}

func (h *Handler) GetWithdrawals(c echo.Context) error {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		return c.String(http.StatusUnauthorized, "unauthorized")
	}

	withdrawals, err := h.service.GetWithdrawals(c.Request().Context(), userID)
	if err != nil {
		return c.String(http.StatusInternalServerError, "internal error")
	}

	if len(withdrawals) == 0 {
		return c.NoContent(http.StatusNoContent)
	}

	return c.JSON(http.StatusOK, withdrawals)
}
