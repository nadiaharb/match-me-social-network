package models

import (
	"database/sql"
	"fmt"
	"match-me-web/db"
	"match-me-web/internal"
	"time"
)

type ChatMessage struct {
	ID         int       `json:"id"`
	SenderID   int       `json:"sender_id"`
	ReceiverID int       `json:"receiver_id"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
	Read       bool      `json:"read"`
}

type ChatMessageWithUserNames struct {
	ChatMessage
	SenderName   string `json:"senderName"`
	ReceiverName string `json:"receiverName"`
}

type ChatSession struct {
	ID            int               `json:"id"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	LastMessageID *int              `json:"last_message_id"`
	Participants  []ChatParticipant `json:"participants"`
}

type ChatParticipant struct {
	UserID   int       `json:"user_id"`
	JoinedAt time.Time `json:"joined_at"`
}

type UnreadMessages struct {
	UserID        int `json:"user_id"`
	ChatSessionID int `json:"chat_session_id"`
	Count         int `json:"count"`
}

type InitSessionRequest struct {
	User1ID int `json:"user1ID"`
	User2ID int `json:"user2ID"`
}

type InitSessionResponse struct {
	SessionID int `json:"sessionID"`
}

func InitChatSession(user1ID, user2ID int) (int, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		internal.Logger.Printf("error starting transaction: %v", err)
		return 0, fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback()

	var sessionID int
	err = tx.QueryRow(`
        INSERT INTO chat_sessions (created_at, updated_at) 
        VALUES (CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) 
        RETURNING id	
    `).Scan(&sessionID)
	if err != nil {
		internal.Logger.Printf("error creating chat session: %v", err)
		return 0, fmt.Errorf("error creating chat session: %v", err)
	}

	_, err = tx.Exec(`
        INSERT INTO unread_messages (user_id, chat_session_id, count) 
        VALUES ($1, $3, 0), ($2, $3, 0)
    `, user1ID, user2ID, sessionID)
	if err != nil {
		internal.Logger.Printf("error initializing unread messages: %v", err)
		return 0, fmt.Errorf("error initializing unread messages: %v", err)
	}

	if err = tx.Commit(); err != nil {
		internal.Logger.Printf("error committing transaction: %v", err)
		return 0, fmt.Errorf("error committing transaction: %v", err)
	}

	return sessionID, nil
}

// GetChatSessionByParticipants checks if a chat session exists between two users
func GetChatSessionByParticipants(user1ID, user2ID int) (*ChatSession, error) {
	var session ChatSession
	err := db.DB.QueryRow(`
        SELECT cs.id, cs.created_at, cs.updated_at, cs.last_message_id
        FROM chat_sessions cs
        JOIN chat_messages cm1 ON cs.id = cm1.chat_session_id
        JOIN chat_messages cm2 ON cs.id = cm2.chat_session_id
        WHERE (cm1.sender_id = $1 AND cm2.receiver_id = $2) OR (cm1.sender_id = $2 AND cm2.receiver_id = $1)
        LIMIT 1
    `, user1ID, user2ID).Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt, &session.LastMessageID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("error checking for existing chat session: %v", err)
	}
	return &session, nil
}

func GetChatMessages(sessionID, page, pageSize int) ([]ChatMessage, int, error) {
	offset := (page - 1) * pageSize
	var messages []ChatMessage
	var totalCount int

	// Get total count of messages
	err := db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM chat_messages 
        WHERE chat_session_id = $1
    `, sessionID).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	// Fetch paginated messages
	rows, err := db.DB.Query(`
        SELECT id, sender_id, receiver_id, message, timestamp, read
        FROM chat_messages
        WHERE chat_session_id = $1
        ORDER BY timestamp DESC
        LIMIT $2 OFFSET $3
    `, sessionID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg ChatMessage
		err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Message, &msg.Timestamp, &msg.Read)
		if err != nil {
			return nil, 0, err
		}
		messages = append(messages, msg)
	}

	return messages, totalCount, nil
}

// CheckSessionValidity checks if a user has a valid chat session
func CheckSessionValidity(userID int, sessionID int) (bool, error) {
	var count int
	err := db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM unread_messages 
        WHERE chat_session_id = $1 AND user_id = $2
    `, sessionID, userID).Scan(&count)

	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		internal.Logger.Printf("error checking session validity: %v", err)
		return false, fmt.Errorf("error checking session validity: %v", err)
	}

	return count > 0, nil
}

// updateMessageReadStatus updates the read status of a message
func UpdateMessageReadStatus(sessionID int, messageID int, read bool) error {
	internal.Logger.Printf("UpdateMessageRead received messageid: %v", messageID)
	_, err := db.DB.Exec(`
        UPDATE chat_messages 
        SET read = $1 
        WHERE chat_session_id = $2 AND id = $3
    `, read, sessionID, messageID)
	if err != nil {
		internal.Logger.Printf("Error updating read status for message %d: %v", messageID, err)
		return fmt.Errorf("error updating read status for message %d: %v", messageID, err)
	}
	return nil
}
