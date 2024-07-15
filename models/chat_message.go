package models

import (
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
