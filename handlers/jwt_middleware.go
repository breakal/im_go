package handlers

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/dgrijalva/jwt-go"
)

// AuthRequired 是一个 JWT 中间件，用于验证请求
func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 从请求头获取 Authorization 字段
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is missing"})
            c.Abort()
            return
        }

        // 验证 token 格式是否正确 (Bearer <token>)
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Authorization header format"})
            c.Abort()
            return
        }

        tokenString := parts[1]

        // 解析并验证 token
        token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
            return jwtKey, nil
        })

        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
            c.Abort()
            return
        }

        // 检查 token 是否有效
        if !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        // 将用户信息（从 token 中解析出来）存入上下文，供后续路由使用
        claims := token.Claims.(*Claims)
        c.Set("username", claims.Username)

        // Token 验证成功，继续处理请求
        c.Next()
    }
}