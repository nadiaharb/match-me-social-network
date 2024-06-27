package services

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func InitDB(dataSourceName string) error {
	var err error
	db, err = sql.Open("postgres", dataSourceName)
	if err != nil {
		return err
	}
	err = db.Ping()
	if err != nil {
		log.Print("ERROR PINGING DB!")
		return err
	}

	createTables()
	log.Print("Tables successfully initialized")
	return nil
}

func createTables() {
	createUserTable := `CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        profile_picture VARCHAR(255),
		email VARCHAR(255) UNIQUE NOT NULL
    );`

	createProfileTable := `CREATE TABLE IF NOT EXISTS profiles (
        user_id INTEGER PRIMARY KEY REFERENCES users(id),
        about_me TEXT
    );`

	createBioTable := `CREATE TABLE IF NOT EXISTS bios (
        user_id INTEGER PRIMARY KEY REFERENCES users(id),
        data TEXT
    );`

	createRecommendationsTable := `CREATE TABLE IF NOT EXISTS recommendations (
        id SERIAL PRIMARY KEY,
        user_id INTEGER REFERENCES users(id)
    );`

	createConnectionsTable := `CREATE TABLE IF NOT EXISTS connections (
        id SERIAL PRIMARY KEY,
        user_id INTEGER REFERENCES users(id),
        connected_user_id INTEGER REFERENCES users(id)
    );`

	createChatMessagesTable := `CREATE TABLE IF NOT EXISTS chat_messages (
        id SERIAL PRIMARY KEY,
        sender_id INTEGER REFERENCES users(id),
        receiver_id INTEGER REFERENCES users(id),
        message TEXT,
        timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
    );`

	executeTableCreation(createUserTable)
	executeTableCreation(createProfileTable)
	executeTableCreation(createBioTable)
	executeTableCreation(createRecommendationsTable)
	executeTableCreation(createConnectionsTable)
	executeTableCreation(createChatMessagesTable)
}

func executeTableCreation(query string) {
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("Failed to execute table creation query: %v", err)
	} else {
		log.Printf("Successfully executed query: %s", query)
	}
}
