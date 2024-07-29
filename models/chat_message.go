package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"match-me-web/db"
	"match-me-web/internal"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

type ChatMessage struct {
	ID         int       `json:"id"`
	SenderID   int       `json:"sender_id"`
	ReceiverID int       `json:"receiver_id"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
	Read       bool      `json:"read"`
	ReadBy     []int     `json:"readBy"` // List of user IDs who have read the message

}

type ChatMessageWithUserNames struct {
	ChatMessage
	SenderName   string `json:"senderName"`
	ReceiverName string `json:"receiverName"`
}

type ChatSessionWithUnreadCount struct {
	ChatSession
	UnreadMessagesCount int `json:"unread_messages_count"`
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

// InitChatSession initializes a chat session between two users
func InitChatSession(user1ID, user2ID int) (int, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		internal.Logger.Printf("error starting transaction: %v", err)
		return 0, fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback()

	var sessionID int
	err = tx.QueryRow(`
		INSERT INTO chat_sessions (created_at, updated_at, participants) 
		VALUES (CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, $1) 
		RETURNING id	
	`, pq.Array([]int{user1ID, user2ID})).Scan(&sessionID)
	if err != nil {
		internal.Logger.Printf("error creating chat session: %v", err)
		return 0, fmt.Errorf("error creating chat session: %v", err)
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
		SELECT id, created_at, updated_at, last_message_id
		FROM chat_sessions
		WHERE $1 = ANY(participants) AND $2 = ANY(participants)
		LIMIT 1
	`, user1ID, user2ID).Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt, &session.LastMessageID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		internal.Logger.Printf("Error checking for existing session: %v", err)
		return nil, fmt.Errorf("error checking for existing chat session: %v", err)
	}
	internal.Logger.Printf("Found existing session %d for users %d and %d", session.ID, user1ID, user2ID)
	return &session, nil
}

// GetSortedChatSessions retrieves chat sessions for a user sorted by the number of unread messages.
func GetSortedChatSessions(userID int) ([]ChatSessionWithUnreadCount, error) {
	query := `
        SELECT 
            cs.id,
            cs.created_at,
            cs.updated_at,
            cs.last_message_id,
            (
                SELECT COUNT(*)
                FROM chat_messages cm
                LEFT JOIN read_receipts rr ON cm.id = rr.message_id
                WHERE cm.chat_session_id = cs.id AND rr.user_id = $1 AND rr.read_at IS NULL
            ) AS unread_messages_count,
            ARRAY(
                SELECT json_build_object(
                    'user_id', u.id,
                    'joined_at', cp.joined_at
                )
                FROM unnest(cs.participants) WITH ORDINALITY as p(user_id, ord)
                JOIN users u ON u.id = p.user_id
                JOIN chat_participants cp ON cp.user_id = u.id
                WHERE cs.id = cp.chat_session_id
                ORDER BY ord
            ) AS participants
        FROM 
            chat_sessions cs
        WHERE 
            $1 = ANY(cs.participants)
        ORDER BY 
            unread_messages_count DESC, 
            cs.updated_at DESC;
    `

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		internal.Logger.Printf("Error retrieving chat sessions: %v", err)
		return nil, fmt.Errorf("error retrieving chat sessions: %v", err)
	}
	defer rows.Close()

	var sessions []ChatSessionWithUnreadCount

	for rows.Next() {
		var session ChatSessionWithUnreadCount
		var participants []byte // To store the JSON array of participants

		err := rows.Scan(
			&session.ID,
			&session.CreatedAt,
			&session.UpdatedAt,
			&session.LastMessageID,
			&session.UnreadMessagesCount,
			&participants,
		)
		if err != nil {
			internal.Logger.Printf("Error scanning chat session: %v", err)
			return nil, fmt.Errorf("error scanning chat session: %v", err)
		}

		// Parse participants JSON array
		err = json.Unmarshal(participants, &session.Participants)
		if err != nil {
			internal.Logger.Printf("Error parsing participants JSON: %v", err)
			return nil, fmt.Errorf("error parsing participants JSON: %v", err)
		}

		sessions = append(sessions, session)
	}

	return sessions, nil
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

	// Fetch paginated messages with readBy information
	rows, err := db.DB.Query(`
        SELECT 
            cm.id, 
            cm.sender_id, 
            cm.receiver_id, 
            cm.message, 
            cm.timestamp, 
            ARRAY_AGG(rr.user_id) FILTER (WHERE rr.read_at IS NOT NULL) AS read_by
        FROM chat_messages cm
        LEFT JOIN read_receipts rr ON cm.id = rr.message_id
        WHERE cm.chat_session_id = $1
        GROUP BY cm.id
        ORDER BY cm.timestamp DESC
        LIMIT $2 OFFSET $3
    `, sessionID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var msg ChatMessage
		var readBy pq.Int64Array
		err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Message, &msg.Timestamp, &readBy)
		if err != nil {
			return nil, 0, err
		}
		// Convert pq.Int64Array to []int
		for _, id := range readBy {
			msg.ReadBy = append(msg.ReadBy, int(id))
		}
		messages = append(messages, msg)
	}

	return messages, totalCount, nil
}

// CheckSessionValidity checks if a user has a valid chat session by verifying messages in that session
func CheckSessionValidity(userID int, sessionID int) (bool, error) {
	var count int
	err := db.DB.QueryRow(`
        SELECT COUNT(*) 
        FROM chat_sessions 
        WHERE id = $1 AND $2 = ANY(participants)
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
func UpdateMessageReadStatus(sessionID int, messageID int, userID int) error {
	internal.Logger.Printf("UpdateMessageRead received messageID: %v, userID: %v", messageID, userID)
	_, err := db.DB.Exec(`
        UPDATE read_receipts 
        SET read_at = CURRENT_TIMESTAMP
        WHERE message_id = $1 AND user_id = $2
    `, messageID, userID)
	if err != nil {
		internal.Logger.Printf("Error updating read status for message %d: %v", messageID, err)
		return fmt.Errorf("error updating read status for message %d: %v", messageID, err)
	}
	return nil
}

func GetMessageReadBy(messageID int) ([]int, error) {
	var readBy []int
	rows, err := db.DB.Query(`
        SELECT user_id 
        FROM read_receipts 
        WHERE message_id = $1 AND read_at IS NOT NULL
    `, messageID)
	if err != nil {
		return nil, fmt.Errorf("error fetching read receipts: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userID int
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("error scanning read receipts: %v", err)
		}
		readBy = append(readBy, userID)
	}

	return readBy, nil
}

func GetChatSessionsByUser(userID int) ([]ChatSession, error) {

	query := `
		SELECT id, created_at, updated_at, last_message_id, participants::text
		FROM chat_sessions
		WHERE $1 = ANY(participants)
		ORDER BY updated_at DESC
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []ChatSession

	for rows.Next() {
		var session ChatSession
		var participantsStr string

		err := rows.Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt, &session.LastMessageID, &participantsStr)
		if err != nil {
			return nil, err
		}

		// Parse participantsStr
		var participants []ChatParticipant
		participantsArray := strings.Trim(participantsStr, "{}")
		if participantsArray != "" {
			ids := strings.Split(participantsArray, ",")
			for _, idStr := range ids {
				id, err := strconv.Atoi(strings.TrimSpace(idStr))
				if err != nil {
					return nil, err
				}
				participants = append(participants, ChatParticipant{
					UserID:   id,
					JoinedAt: time.Now(),
				})
			}
		}

		session.Participants = participants
		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}
