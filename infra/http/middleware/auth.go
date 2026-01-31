package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/robiuzzaman4/nano/infra/config"
	"github.com/robiuzzaman4/nano/utils"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

func Auth(allowedRoles []string, next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		// take header and check validation
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			utils.SendResponse(w, http.StatusUnauthorized, false, "Authorization token required", nil)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		cfg := config.GetConfig()

		// parse token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(cfg.JwtSecretKey), nil
		})

		if err != nil || !token.Valid {
			utils.SendResponse(w, http.StatusUnauthorized, false, "Invalid or expired token", nil)
			return
		}

		// check is allowed for the resource and then update ctx
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userRole := claims["role"].(string)
			userID := int(claims["user_id"].(float64))

			isAllowed := false

			for _, role := range allowedRoles {
				if role == userRole {
					isAllowed = true
					break
				}
			}

			if isAllowed {
				ctx := context.WithValue(r.Context(), UserIDKey, userID)
				ctx = context.WithValue(ctx, RoleKey, userRole)

				next(w, r.WithContext(ctx))
				return
			}
		}

		utils.SendResponse(w, http.StatusForbidden, false, "You don't have permission to access this resource", nil)
	}
}

func GetUserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(UserIDKey).(int)
	return id, ok
}
func GetUserRoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(RoleKey).(string)
	return role, ok
}
