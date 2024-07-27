package controllers

import (
	"encoding/json"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"sync"

	"golang.org/x/net/websocket"
)

type Message struct {
	Type   string `json:"type"`
	UserID int    `json:"userId"`
	Status string `json:"status"`
}

// Active users map and mutex for concurrency control
var activeUsers = struct {
	sync.RWMutex
	users map[int]*websocket.Conn
}{users: make(map[int]*websocket.Conn)}

func WsHandler(ws *websocket.Conn) {
	defer ws.Close()
	internal.Logger.Println("WebSocket connection closed")

	cookie, err := ws.Request().Cookie("token")
	if err != nil {
		if err == http.ErrNoCookie {
			ws.Close()
			internal.Logger.Print("Token cookie is missing")
			return
		}
		ws.Close()
		internal.Logger.Printf("Error retrieving token cookie: %v", err)
		return
	}

	token := cookie.Value
	if token == "" {
		ws.Close()
		internal.Logger.Print("Token is empty")
		return
	}
	// Validate the token
	claims, err := ValidateJWTForChat(token)
	if err != nil {
		ws.Close()
		internal.Logger.Printf("Invalid token: %v", err)
		return
	}
	internal.Logger.Printf("Token validated. UserID: %d", claims.UserID)

	// Add user to active users map
	activeUsers.Lock()
	activeUsers.users[claims.UserID] = ws
	activeUsers.Unlock()

	// Notify about current active users
	sendActiveUsers(ws)

	HandleConnections(ws, claims)

	// Remove user from active users map on disconnect
	activeUsers.Lock()
	delete(activeUsers.users, claims.UserID)
	activeUsers.Unlock()
}

func HandleConnections(ws *websocket.Conn, claims *models.Claims) {
	defer func() {
		ws.Close()
		internal.Logger.Println("WebSocket connection closed")
	}()

	for {
		var msg string
		err := websocket.Message.Receive(ws, &msg)
		if err != nil {
			if err.Error() == "EOF" {
				internal.Logger.Println("Client has disconnected")
			} else {
				internal.Logger.Printf("Read error: %v", err)
			}
			break
		}

		internal.Logger.Printf("Received message: %s", msg)

		var message map[string]interface{}
		json.Unmarshal([]byte(msg), &message)

		if message["type"] == "ping" {
			// Respond with a pong message
			pongMessage := map[string]string{"type": "pong"}
			websocket.JSON.Send(ws, pongMessage)
		}

		sendActiveUsers(ws)
	}
}

func sendActiveUsers(ws *websocket.Conn) {
	activeUsers.RLock()
	userIDs := make([]int, 0, len(activeUsers.users))
	for userID := range activeUsers.users {
		userIDs = append(userIDs, userID)
	}
	activeUsers.RUnlock()

	response := map[string]interface{}{
		"type":    "authResponse",
		"status":  "success",
		"userIds": userIDs,
	}

	websocket.JSON.Send(ws, response)
}
