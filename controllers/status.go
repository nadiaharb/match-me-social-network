package controllers

import (
	"log"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"

	"golang.org/x/net/websocket"
)

type Message struct {
	Type   string `json:"type"`
	UserID int    `json:"userId"`
	Status string `json:"status"`
}

func WsHandler(ws *websocket.Conn) {

	// Extract the JWT token from the query parameter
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

	// Handle WebSocket communication
	HandleConnections(ws, claims)
}

func HandleConnections(ws *websocket.Conn, claims *models.Claims) {
	defer func() {
		ws.Close()
		log.Println("WebSocket connection closed")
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
		default:
			// Handle other message types
			log.Printf("Received message: %s", msg.Type)

			// Send authentication response including UserID
			response := map[string]interface{}{
				"type":   "authResponse",
				"status": "success",
				"userId": claims.UserID,
			}
			err = websocket.JSON.Send(ws, response)
			if err != nil {
				log.Printf("Write error: %v", err)
				break
			}
		}
	}
}
