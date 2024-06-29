package db

import (
	"match-me-web/internal"
)

// Lets make sure all table init logic is in one file, it really really helps legibility
func CreateTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users(
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			profile_picture VARCHAR(255),
			about_me TEXT,
			bio TEXT,
			email VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS user_recommendations (
            user_id INT,
            recommendation_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id),
            FOREIGN KEY (recommendation_id) REFERENCES users(id)
        );`,

		`CREATE TABLE IF NOT EXISTS user_connections (
            user_id INT,
            connection_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id),
            FOREIGN KEY (connection_id) REFERENCES users(id)
        );`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id SERIAL PRIMARY KEY,
			sender_id INT REFERENCES users(id),
			receiver_id INT REFERENCES users(id),
			message TEXT,
			timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
	}
	// Made db initialization logic more granular, so that if any one query fails we get appropriate error handling
	for _, query := range queries {
		executeTableCreation(query)
	}
	return nil
}

func executeTableCreation(query string) {
	_, err := DB.Exec(query)
	if err != nil {
		internal.Logger.Fatalf("Failed to execute table creation query: %v", err)
	} else {
		internal.Logger.Printf("Successfully executed query: %s", query)
	}
}
