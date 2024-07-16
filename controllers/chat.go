package controllers

/*
import (
	"encoding/json"
	"fmt"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"sync"

	"golang.org/x/net/websocket"
)

type InitSessionRequest struct {
	User1ID int `json:"user1ID"`
	User2ID int `json:"user2ID"`
}

type InitSessionResponse struct {
	SessionID int `json:"sessionID"`
}

var activeConnections = struct {
	sync.RWMutex
	connections map[int]*websocket.Conn
}{connections: make(map[int]*websocket.Conn)}

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// /ws/chat/{sessionId}
// This is the handler that handles the WebSocket data
func ChatSession(ws *websocket.Conn) {
	// Extract the JWT token from the query parameter
	token := ws.Request().URL.Query().Get("token")
	if token == "" {
		ws.Close()
		internal.Logger.Print("Token is required")
		return
	}

	// Validate the token
	claims, err := ValidateJWTForChat(token)
	if err != nil {
		ws.Close()
		internal.Logger.Printf("Invalid token: %v", err)
		return
	}

	// Add the connection to the active connections map
	activeConnections.Lock()
	activeConnections.connections[claims.UserID] = ws
	activeConnections.Unlock()
	defer func() {
		activeConnections.Lock()
		delete(activeConnections.connections, claims.UserID)
		activeConnections.Unlock()
		ws.Close()
	}()

	// Handle WebSocket communication
	handleWebSocket(ws, claims)
}

// /api/chat/sessions/init
// This is the handler that initiates the session
func InitSession(w http.ResponseWriter, r *http.Request) {
	var req InitSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	sessionID, err := models.InitChatSession(req.User1ID, req.User2ID)
	if err != nil {
		internal.Logger.Printf("Failed to initiate chat session: %v", err)
		http.Error(w, fmt.Sprintf("Failed to initiate chat session: %v", err), http.StatusInternalServerError)
		return
	}

	resp := InitSessionResponse{SessionID: sessionID}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		internal.Logger.Printf("Failed to write response: %v", err)
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

// handleWebSocket handles the WebSocket communication
func handleWebSocket(ws *websocket.Conn, claims *models.Claims) {
	for {
		var msg string
		if err := websocket.Message.Receive(ws, &msg); err != nil {
			internal.Logger.Printf("Read error: %v", err)
			break
		}
		internal.Logger.Printf("Received message from user %d: %s", claims.UserID, msg)
		// Echo the message back to the client (simple echo server behavior)
		if err := websocket.Message.Send(ws, msg); err != nil {
			internal.Logger.Printf("Write error: %v", err)
			break
		}
	}
}
*/
