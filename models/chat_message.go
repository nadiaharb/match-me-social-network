package models

type ChatMessage struct {
	ID         int
	SenderID   string
	ReceiverID string
	Message    string
	TimeStamp  string // Generate correct time format, plug into db and later process properly when retrieving from JSON?	
}
