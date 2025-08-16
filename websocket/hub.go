// im_server/websocket/hub.go
package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	//"time"
	"im_server/db" // 导入 db 包

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Hub struct {
	clients    map[string]*Client
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.username] = client
			h.mu.Unlock()
			log.Printf("Client registered: %s", client.username)
			// 用户上线，将用户名存入 Redis
			db.Redis.Set(db.Ctx, client.username, "online", 0)

		case client := <-h.unregister:
			if _, ok := h.clients[client.username]; ok {
				h.mu.Lock()
				delete(h.clients, client.username)
				h.mu.Unlock()
				close(client.send)
				log.Printf("Client unregistered: %s", client.username)
				// 用户下线，从 Redis 移除
				db.Redis.Del(db.Ctx, client.username)
			}

		case message := <-h.broadcast:
			// 解码消息，获取目标接收者
			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				log.Printf("error unmarshalling broadcast message: %v", err)
				continue
			}

			// 检查目标用户是否在线
			h.mu.Lock()
			if client, ok := h.clients[msg.To]; ok {
				// 目标用户在线，将消息发送给它
				select {
				case client.send <- message:
					log.Printf("Message from %s sent to %s", msg.From, msg.To)
				default:
					close(client.send)
					delete(h.clients, client.username)
					log.Printf("Client %s is unreachable, removing from hub", msg.To)
				}
			} else {
				log.Printf("Message from %s for %s, but target user is not online.", msg.From, msg.To)
			}
			h.mu.Unlock()
		}
	}
}

// Upgrade a standard HTTP connection to a WebSocket connection.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// 在生产环境中，你需要验证 origin
		return true
	},
}

// ServeWs handles websocket requests from the peer.
func ServeWs(hub *Hub, c *gin.Context) {
	// 从 Gin 的上下文中获取用户名
	username, ok := c.Get("username")
	if !ok || username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		username: username.(string),
	}
	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}
