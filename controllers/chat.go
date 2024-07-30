package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/db"
	errors_middleware "match-me-web/errorsMiddleware"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/websocket"
)

type ChatMessage struct {
	ID         int       `json:"id"` // This is the ID of the ChatMessage.
	Type       string    `json:"type"`
	Content    string    `json:"content"`    // This is the message itself
	SenderID   string    `json:"senderId"`   // This is the senders' ID we can use it to fetch their username
	ReceiverID string    `json:"receiverId"` // This is the senders' ID we can use it to fetch their username
	SessionID  int       `json:"sessionId"`  // This is the related sessions' chat ID
	Timestamp  time.Time `json:"timestamp"`  // Timestamp as per spec
	ReadBy     []int     `json:"readBy"`     // List of user IDs who have read the message
}

type TypingIndicator struct {
	Type      string `json:"type"`
	SessionID int    `json:"sessionId"`
	SenderID  int    `json:"senderId"`
	IsTyping  bool   `json:"isTyping"`
}

// Active web socket connections the server has to manage
var activeConnections = struct {
	sync.RWMutex
	connections map[int]map[int]map[*websocket.Conn]bool // sessionID -> userID -> connection
}{connections: make(map[int]map[int]map[*websocket.Conn]bool)}

// Map used to contain session participants
var sessionParticipants = struct {
	sync.RWMutex
	participants map[int]map[int]bool
}{participants: make(map[int]map[int]bool)}

// /ws/chat/{sessionId}
// This is the handler that handles the WebSocket data
func ChatSession(ws *websocket.Conn) {
	// Extract the sessionId from the URL path
	internal.Logger.Printf("WebSocket request incoming: %v", ws.Request().URL.Path)
	pathParts := strings.Split(ws.Request().URL.Path, "/")
	if len(pathParts) < 4 {
		internal.Logger.Print("Invalid URL path for chat session")
		ws.Close()
		return
	}
	sessionIDStr := pathParts[len(pathParts)-1]
	internal.Logger.Printf("Session ID: %v", sessionIDStr)

	sessionID, err := strconv.Atoi(sessionIDStr) // convert extracted ID to string
	if err != nil {
		internal.Logger.Printf("Invalid session ID: %v", err)
		ws.Close()
		return
	}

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

	// Add the connection to the active connections map
	activeConnections.Lock()
	if activeConnections.connections[sessionID] == nil {
		activeConnections.connections[sessionID] = make(map[int]map[*websocket.Conn]bool)
	}
	if activeConnections.connections[sessionID][claims.UserID] == nil {
		activeConnections.connections[sessionID][claims.UserID] = make(map[*websocket.Conn]bool)
	}
	activeConnections.connections[sessionID][claims.UserID][ws] = true
	activeConnections.Unlock()
	// Handle WebSocket communication
	handleWebSocket(ws, claims, sessionID)
}

// /api/chat/sessions/init
// This is the handler that initiates the session
func InitSession(w http.ResponseWriter, r *http.Request) {
	var req models.InitSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Check if a chat session already exists between the two users
	session, err := models.GetChatSessionByParticipants(req.User1ID, req.User2ID)
	if err != nil {
		internal.Logger.Printf("Failed to check for existing chat session: %v", err)
		http.Error(w, fmt.Sprintf("Failed to check for existing chat session: %v", err), http.StatusInternalServerError)
		return
	}

	var sessionID int
	if session != nil {
		// Existing chat session found, use the existing session ID
		sessionID = session.ID
		internal.Logger.Printf("Restoring existing chat session %d for users %d and %d", sessionID, req.User1ID, req.User2ID)
	} else {
		// No existing chat session found, create a new one
		sessionID, err = models.InitChatSession(req.User1ID, req.User2ID)
		if err != nil {
			internal.Logger.Printf("Failed to initiate chat session: %v", err)
			http.Error(w, fmt.Sprintf("Failed to initiate chat session: %v", err), http.StatusInternalServerError)
			return
		}
		internal.Logger.Printf("Created new chat session %d for users %d and %d", sessionID, req.User1ID, req.User2ID)
	}

	resp := models.InitSessionResponse{SessionID: sessionID}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		internal.Logger.Printf("Failed to write response: %v", err)
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

// GetSessionMessages handles fetching chat messages for a session
func GetSessionMessages(w http.ResponseWriter, r *http.Request) {
	internal.Logger.Printf("Get Session Messages handler called")
	userContextID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	// Extract sessionID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/chat/sessions/")
	path = strings.TrimSuffix(path, "/messages")
	internal.Logger.Printf("Path: %v", path)
	sessionID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid session ID", http.StatusBadRequest)
		return
	}

	// Parse pagination parameters
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	pageSize, err := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if err != nil || pageSize < 1 {
		pageSize = 20
	}

	// Fetch messages from the database
	messages, totalCount, err := models.GetChatMessages(sessionID, page, pageSize)
	if err != nil {
		internal.Logger.Printf("Failed to fetch chat messages: %v", err)
		http.Error(w, "Failed to fetch chat messages", http.StatusInternalServerError)
		return
	}
	if len(messages) == 0 {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(nil); err != nil {
			internal.Logger.Printf("Failed to write response: %v", err)
			http.Error(w, "Failed to write response", http.StatusInternalServerError)
		}
		return
	}
	//Check if user eligible to see chat session
	firstMessage := messages[0]

	if firstMessage.SenderID != userContextID && firstMessage.ReceiverID != userContextID {
		internal.Logger.Printf("Unauthorized access attempt by userID: %d", userContextID)
		w.Header().Set("X-Auth-Status", "Unauthorized")
		errors_middleware.HandleError(w, fmt.Errorf("unauthorized %v", err))
		return
	}

	// Collect user IDs to fetch their names
	userIDs := map[int]struct{}{}
	for _, msg := range messages {
		userIDs[msg.SenderID] = struct{}{}
		userIDs[msg.ReceiverID] = struct{}{}
	}

	// Convert userIDs map to slice
	var ids []int
	for id := range userIDs {
		ids = append(ids, id)
	}

	// Fetch user names from the database
	userNames, err := models.GetUserNamesByIDs(ids)
	if err != nil {
		internal.Logger.Printf("Failed to fetch user names: %v", err)
		http.Error(w, "Failed to fetch user names", http.StatusInternalServerError)
		return
	}

	// Prepare the response with user names
	response := struct {
		Messages    []models.ChatMessageWithUserNames `json:"messages"`
		TotalCount  int                               `json:"totalCount"`
		CurrentPage int                               `json:"currentPage"`
		TotalPages  int                               `json:"totalPages"`
	}{
		Messages:    addUserNamesToMessages(messages, userNames),
		TotalCount:  totalCount,
		CurrentPage: page,
		TotalPages:  (totalCount + pageSize - 1) / pageSize,
	}

	// Return messages as JSON
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		internal.Logger.Printf("Failed to write response: %v", err)
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

// addUserNamesToMessages adds user names to each message
func addUserNamesToMessages(messages []models.ChatMessage, userNames map[int]string) []models.ChatMessageWithUserNames {
	var messagesWithUserNames []models.ChatMessageWithUserNames
	for _, msg := range messages {
		messagesWithUserNames = append(messagesWithUserNames, models.ChatMessageWithUserNames{
			ChatMessage:  msg,
			SenderName:   userNames[msg.SenderID],
			ReceiverName: userNames[msg.ReceiverID],
		})
	}
	return messagesWithUserNames
}

func handleWebSocket(ws *websocket.Conn, claims *models.Claims, sessionID int) {
	defer func() {
		activeConnections.Lock()
		delete(activeConnections.connections[sessionID][claims.UserID], ws)
		if len(activeConnections.connections[sessionID][claims.UserID]) == 0 {
			delete(activeConnections.connections[sessionID], claims.UserID)
		}
		if len(activeConnections.connections[sessionID]) == 0 {
			delete(activeConnections.connections, sessionID)
		}
		activeConnections.Unlock()
		ws.Close()
	}()

	for {
		var msg map[string]interface{}
		if err := websocket.JSON.Receive(ws, &msg); err != nil {
			internal.Logger.Printf("Read error: %v", err)
			break
		}
		internal.Logger.Printf("Received message from user %d: %v", claims.UserID, msg)

		// Determine the message type and handle accordingly
		if msgType, ok := msg["type"]; ok {
			switch msgType {
			case "chat":
				handleChatMessage(ws, claims, sessionID, msg)
			case "typing":
				handleTypingIndicator(ws, sessionID, claims.UserID, msg)
			case "read":
				handleReadIndicator(ws, sessionID, claims.UserID, msg)
			default:
				internal.Logger.Printf("Unknown message type: %v", msgType)
			}
		} else {
			internal.Logger.Printf("Message type not specified")
		}
	}
}

func handleChatMessage(ws *websocket.Conn, claims *models.Claims, sessionID int, msg map[string]interface{}) {
	content, _ := msg["content"].(string)
	internal.Logger.Printf("Msg: %v", msg)
	internal.Logger.Printf("Messaged received: %v", content)
	receiverID, _ := (msg["receiverId"].(float64))
	internal.Logger.Printf("\nReceiver ID: %v", msg["receiverId"])
	if !validateSender(claims.UserID, sessionID) {
		internal.Logger.Printf("User %d is not part of chat session %d", claims.UserID, sessionID)
		return
	}

	// Convert msg["readBy"] to a []string
	readByInterface, ok := msg["readBy"].([]interface{})
	internal.Logger.Printf("%v", readByInterface...)
	if !ok {
		internal.Logger.Printf("readBy is not a valid array")
		return
	}

	readByIncoming := make([]float64, len(readByInterface))
	for i, v := range readByInterface {
		readByIncoming[i], ok = v.(float64)
		if !ok {
			internal.Logger.Printf("%v of length %v is not a valid int", readByIncoming[i], len(readByIncoming))
			return
		}
	}
	messageID, err := saveMessage(claims.UserID, int(receiverID), sessionID, content, readByIncoming)
	if err != nil {
		internal.Logger.Printf("Error saving message: %v", err)
		return
	}

	// Fetch read receipts
	readBy, err := models.GetMessageReadBy(messageID)
	if err != nil {
		internal.Logger.Printf("Error getting read_by for message %d: %v", messageID, err)
		readBy = []int{claims.UserID} // Fallback to initializing with sender's ID
	}

	chatMsg := ChatMessage{
		ID: messageID,
		//UUID:       uuid.NewString(), // Generate a unique ID, // Set ID if needed
		Type:       "chat",
		Content:    content,
		SenderID:   strconv.Itoa(claims.UserID),
		ReceiverID: strconv.Itoa(int(receiverID)),
		SessionID:  sessionID,
		Timestamp:  time.Now().UTC(),
		ReadBy:     readBy,
	}
	broadcastMessage(chatMsg)
}

func validateSender(userID, sessionID int) bool {
	// Implement validation logic to check if the user is part of the chat session
	valid, _ := models.CheckSessionValidity(userID, sessionID)
	return valid
}

func saveMessage(senderID, receiverID, sessionID int, content string, readBy []float64) (int, error) {
	timestamp := time.Now().UTC()
	var messageID int
	err := db.DB.QueryRow(`
        INSERT INTO chat_messages (sender_id, receiver_id, message, timestamp, chat_session_id) 
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `, senderID, receiverID, content, timestamp, sessionID).Scan(&messageID)
	if err != nil {
		internal.Logger.Printf("Error saving message: %v", err)
		return 0, fmt.Errorf("error saving message: %v", err)
	}

	// Update the last_message_id in the chat_sessions table
	_, err = db.DB.Exec(`
        UPDATE chat_sessions 
        SET last_message_id = $1,
            updated_at = $2
        WHERE id = $3
    `, messageID, timestamp, sessionID)
	if err != nil {
		internal.Logger.Printf("Error updating chat session: %v", err)
		return 0, fmt.Errorf("error updating chat session: %v", err)
	}

	// Initialize read receipts for the new message
	// Read receipt for the sender with current timestamp
	_, err = db.DB.Exec(`
        INSERT INTO read_receipts (message_id, user_id, read_at) 
        VALUES ($1, $2, $3)
    `, messageID, senderID, timestamp)
	if err != nil {
		internal.Logger.Printf("Error initializing read receipt for sender: %v", err)
		return 0, fmt.Errorf("error initializing read receipt for sender: %v", err)
	}

	// Read receipts for additional participants with NULL read_at
	// Read receipts for additional participants with NULL read_at
	for _, userID := range readBy {
		if int(userID) != senderID {
			internal.Logger.Print("Inserting userID")
			_, err = db.DB.Exec(`
                INSERT INTO read_receipts (message_id, user_id, read_at) 
                VALUES ($1, $2, NULL)
            `, messageID, userID)
			if err != nil {
				internal.Logger.Printf("Error initializing read receipt for user %d: %v", userID, err)
				return 0, fmt.Errorf("error initializing read receipt for user %d: %v", userID, err)
			}
		}
	}

	return messageID, nil
}

func broadcastMessage(msg ChatMessage) {
	internal.Logger.Printf("Broadcasting message: %v", msg)
	activeConnections.RLock()
	defer activeConnections.RUnlock()
	if sessionConns, ok := activeConnections.connections[msg.SessionID]; ok {
		for _, conns := range sessionConns {
			for conn := range conns {
				if err := websocket.JSON.Send(conn, msg); err != nil {
					internal.Logger.Printf("Error broadcasting message in Chat Session %d: %v", msg.SessionID, err)
					conn.Close()
					delete(conns, conn)
				}
			}
		}
	}
}

// handleTypingIndicator handles broadcasting typing indicators to session participants
func handleTypingIndicator(ws *websocket.Conn, sessionID int, userID int, msg map[string]interface{}) {
	isTyping, _ := msg["isTyping"].(bool)
	internal.Logger.Printf("SessionID: %v, UserID: %v, IsTyping: %v", sessionID, userID, isTyping)

	typingIndicator := TypingIndicator{
		SessionID: sessionID,
		SenderID:  userID,
		IsTyping:  isTyping,
		Type:      "typing",
	}

	broadcastTypingIndicator(typingIndicator)
}

func handleReadIndicator(ws *websocket.Conn, sessionID int, userID int, msg map[string]interface{}) {
	internal.Logger.Printf("Received msg: %v", msg)
	messageIDFloat, ok := msg["messageId"].(float64)
	if !ok {
		internal.Logger.Printf("Error asserting messageId to float64")
		return
	}
	messageID := int(messageIDFloat)

	internal.Logger.Printf("State of messageID: %v", messageID)

	// Update the read status in the read_receipts table
	if err := models.UpdateMessageReadStatus(sessionID, messageID, userID); err != nil {
		internal.Logger.Printf("Error updating read status for message %d: %v", messageID, err)
		return
	}

	// Fetch updated read receipts
	readBy, err := models.GetMessageReadBy(messageID)
	if err != nil {
		internal.Logger.Printf("Error fetching read receipts for message %d: %v", messageID, err)
		return
	}

	// Broadcast the updated message with read status to all clients in the session
	readIndicator := ChatMessage{
		ID:        messageID,
		Type:      "chat",
		SessionID: sessionID,
		ReadBy:    readBy,
	}

	broadcastMessage(readIndicator)
}

// broadcastTypingIndicator broadcasts the typing status to other users in the session
func broadcastTypingIndicator(indicator TypingIndicator) {
	activeConnections.RLock()
	defer activeConnections.RUnlock()
	if sessionConns, ok := activeConnections.connections[indicator.SessionID]; ok {
		for uid, conns := range sessionConns {
			if uid != indicator.SenderID {
				for conn := range conns {
					if err := websocket.JSON.Send(conn, indicator); err != nil {
						internal.Logger.Printf("Error broadcasting typing indicator in Chat Session %d: %v", indicator.SessionID, err)
						conn.Close()
						delete(conns, conn)
					}
				}
			}
		}
	}
}
