package controllers

import (
	"log"
	"match-me-web/internal"
	"sync"

	"golang.org/x/net/websocket"
)

var (
	onlineUsers     sync.Map
	onlineUsersChan = make(chan struct{}, 1)
)

type Message struct {
	Type    string      `json:"type"`
	UserID  int         `json:"userId"`
	Payload interface{} `json:"payload"`
}

func WsHandler(ws *websocket.Conn) {
	cookie, err := ws.Request().Cookie("token")
	if err != nil {
		ws.Close()
		internal.Logger.Print("Token cookie is missing")
		return
	}

	token := cookie.Value
	if token == "" {
		ws.Close()
		internal.Logger.Print("Token is empty")
		return
	}

	claims, err := ValidateJWTForChat(token)
	if err != nil {
		ws.Close()
		internal.Logger.Printf("Invalid token: %v", err)
		return
	}

	userID := claims.UserID
	onlineUsers.Store(userID, ws)
	triggerBroadcastOnlineUsers()

	defer func() {
		onlineUsers.Delete(userID)
		ws.Close()
		triggerBroadcastOnlineUsers()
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

		if msg.Type == "ping" {
			err := websocket.JSON.Send(ws, Message{Type: "pong"})
			if err != nil {
				log.Printf("Pong error: %v", err)
				return
			}
			onlineUsers.Store(userID, ws)
		} else {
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

func triggerBroadcastOnlineUsers() {
	select {
	case onlineUsersChan <- struct{}{}:
	default:
	}
}

func broadcastOnlineUsers() {
	for range onlineUsersChan {
		users := getOnlineUsers()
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

func init() {
	go broadcastOnlineUsers()
}
