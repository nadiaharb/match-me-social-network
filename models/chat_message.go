package models

import "time"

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
