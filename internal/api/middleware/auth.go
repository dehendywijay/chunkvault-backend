package middleware

import (
    "file-storage/pkg/jwt"
    "file-storage/pkg/response"
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
)

const UserIDKey = "userID"
const UserEmailKey = "userEmail"

func Auth(jwtSvc *jwt.JWTService) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("missing or invalid token"))
            return
        }

        tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
        claims, err := jwtSvc.Validate(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error("token expired or invalid"))
            return
        }

        c.Set(UserIDKey, claims.UserID)
        c.Set(UserEmailKey, claims.Email)
        c.Next()
    }
}