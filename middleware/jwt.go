package middleware

import (
    "net/http"
    "strings"
    "vfitbackend/config"
    "github.com/dgrijalva/jwt-go"
    "github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        header := c.GetHeader("Authorization")
        if header == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing auth header"})
            c.Abort()
            return
        }
        parts := strings.Split(header, " ")
        if len(parts) != 2 {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid auth header"})
            c.Abort()
            return
        }
        tokenString := parts[1]
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return []byte(config.AppConfig.JwtKey), nil
        })
        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        claims := token.Claims.(jwt.MapClaims)
        // jwt lib returns floats for numbers
        c.Set("user_id", uint(claims["id"].(float64)))
        c.Set("role", claims["role"].(string))
        c.Next()
    }
}

func RoleRequired(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        r, ok := c.Get("role")
        if !ok || r.(string) != role {
            c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
            c.Abort()
            return
        }
        c.Next()
    }
}
