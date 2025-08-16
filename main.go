// im_server/main.go
package main

import (
	"im_server/db"
	"im_server/handlers"
	"im_server/websocket"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db.Connect()

	r := gin.Default()
	hub := websocket.NewHub()
	go hub.Run()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	authorized := r.Group("/")
	authorized.Use(handlers.AuthRequired())
	{
		// WebSocket 路由，使用一个闭包来传递 Hub 和 Gin 上下文
		authorized.GET("/ws", func(c *gin.Context) {
			websocket.ServeWs(hub, c)
		})

		authorized.GET("/profile", func(c *gin.Context) {
			username, _ := c.Get("username")
			c.JSON(http.StatusOK, gin.H{"message": "Welcome, " + username.(string) + "!"})
		})
	}

	r.Run(":8080")
}