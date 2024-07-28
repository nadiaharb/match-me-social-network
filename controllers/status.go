package controllers

import (
	"log"
	"match-me-web/internal"
	"net/http"
	"sync"

	"golang.org/x/net/websocket"
)

var onlineUsers sync.Map
var onlineUsersMutex sync.Mutex

type Message struct {
	Type    string `json:"type"`
	UserID  int    `json:"userId"`
	Payload any    `json:"payload"`
}

func WsHandler(ws *websocket.Conn) {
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

	userID := claims.UserID
	log.Printf("Token validated. UserID: %d", userID)

	// Track user connection
	onlineUsers.Store(userID, ws)
	broadcastOnlineUsers() // Broadcast the updated list of online users

	defer func() {
		onlineUsers.Delete(userID)
		ws.Close()
		log.Println("WebSocket connection closed")
		broadcastOnlineUsers() // Broadcast the updated list of online users
	}()

	for {
		var msg Message
		err := websocket.JSON.Receive(ws, &msg)
		if err != nil {
			if err.Error() == "EOF" {
				log.Println("Client has disconnected")
			} else {
				log.Printf("Read error: %v", err)
			}
			break
		}

		switch msg.Type {
		case "ping":
			// Respond with a pong message
			pongMessage := Message{Type: "pong"}
			err := websocket.JSON.Send(ws, pongMessage)
			if err != nil {
				log.Printf("Pong error: %v", err)
				return
			}

			// Update online status
			onlineUsers.Store(userID, ws)

		default:
			log.Printf("Received message: %s", msg.Type)

			response := map[string]interface{}{
				"type":   "authResponse",
				"status": "success",
				"userId": userID,
			}
			err = websocket.JSON.Send(ws, response)
			if err != nil {
				log.Printf("Write error: %v", err)
				break
			}
		}
	}
}

func broadcastOnlineUsers() {
	onlineUsersMutex.Lock()
	defer onlineUsersMutex.Unlock()

	users := make(map[int]string)
	onlineUsers.Range(func(key, value interface{}) bool {
		userID := key.(int)
		users[userID] = "online"
		return true
	})

	message := Message{
		Type:    "onlineUsers",
		Payload: users,
	}

	onlineUsers.Range(func(key, value interface{}) bool {
		ws := value.(*websocket.Conn)
		err := websocket.JSON.Send(ws, message)
		if err != nil {
			log.Printf("Error broadcasting online users: %v", err)
		}
		return true
	})
}
func getOnlineUsers() map[int]string {
	users := make(map[int]string)
	onlineUsers.Range(func(key, _ interface{}) bool {
		userID, ok := key.(int)
		if !ok {
			return true
		}
		users[userID] = "online"
		return true
	})
	return users
}

func sendOnlineUsers(ws *websocket.Conn) {
	users := getOnlineUsers()
	onlineMessage := Message{Type: "onlineUsers", Payload: users}
	err := websocket.JSON.Send(ws, onlineMessage)
	if err != nil {
		log.Printf("Error sending online users: %v", err)
	}
}

/*
/////WORKING CODE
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
*/
