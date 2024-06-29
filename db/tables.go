package db

import (
	"fmt"
	"match-me-web/internal"
	"math/rand"
	"time"
)

// Lets make sure all table init logic is in one file, it really really helps legibility
func CreateTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users(
            id SERIAL PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            profile_picture VARCHAR(255) NOT NULL,
            about_me TEXT,
            bio TEXT,
            email VARCHAR(100) UNIQUE NOT NULL,
            password VARCHAR(255) NOT NULL
        );`,
		`CREATE TABLE IF NOT EXISTS user_recommendations (
            user_id INT,
            recommendation_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (recommendation_id) REFERENCES users(id) ON DELETE CASCADE,
            PRIMARY KEY (user_id, recommendation_id)
        );`,
		`CREATE TABLE IF NOT EXISTS user_connections (
            user_id INT,
            connection_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (connection_id) REFERENCES users(id) ON DELETE CASCADE,
            PRIMARY KEY (user_id, connection_id)
        );`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
            id SERIAL PRIMARY KEY,
            sender_id INT REFERENCES users(id) ON DELETE CASCADE,
            receiver_id INT REFERENCES users(id) ON DELETE CASCADE,
            message TEXT NOT NULL,
            timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
        );`,
	}
	// Made db initialization logic more granular, so that if any one query fails we get appropriate error handling
	for _, query := range queries {
		executeTableCreation(query)
	}
	InsertRandomUsers(50)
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

// This is used for testing!
func InsertRandomUsers(count int) error {
	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())

	for i := 0; i < count; i++ {
		name := fmt.Sprintf("User%d", rand.Intn(10000))
		email := fmt.Sprintf("%s@example.com", name)
		password := fmt.Sprintf("pass%d", rand.Intn(10000))
		aboutMe := fmt.Sprintf("About %s", name)
		bio := fmt.Sprintf("Bio for %s", name)
		profilePicture := ("https://localhost:8080/public/static/profile_default.jpg")

		query := `
            INSERT INTO users (name, email, password, about_me, bio, profile_picture)
            VALUES ($1, $2, $3, $4, $5, $6)
        `

		_, err := DB.Exec(query, name, email, password, aboutMe, bio, profilePicture)
		if err != nil {
			internal.Logger.Printf("Failed to insert random user: %v", err)
			return err
		}
	}

	internal.Logger.Printf("Successfully inserted %d random users", count)
	return nil
}
