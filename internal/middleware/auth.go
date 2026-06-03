// Package middleware provides HTTP middleware for the Gophermart system.
package middleware

import (
	"gophermart/internal/service"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

type contextKey string

//нужен чтобы передать дальше по контексту ID пользователя, который мы получили из токена
const UserIDKey contextKey = "user_id"

//проверяем как header так и токен в cookie
func Auth(s *service.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				cookie, err := c.Cookie("token")
				if err == nil {
					authHeader = cookie.Value
				}
			}

			if authHeader == "" {
				return c.String(http.StatusUnauthorized, "unauthorized")
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			userID, err := s.ParseToken(token)
			if err != nil {
				return c.String(http.StatusUnauthorized, "unauthorized")
			}
			c.Set(string(UserIDKey), userID)

			return next(c)
		}
	}
}

func GetUserID(c echo.Context) (int, bool) {
	userID, ok := c.Get(string(UserIDKey)).(int)
	return userID, ok
}
