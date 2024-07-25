package db

import (
	"database/sql"
	"fmt"
	"match-me-web/internal"
	"math/rand"
	"time"
)

// Lets make sure all table init logic is in one file, it really really helps legibility
func CreateTables() error {
	queries := []string{
		// 1. Create users table
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100),
			profile_picture VARCHAR(255),
			about_me TEXT,
			email VARCHAR(100) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL
		);`,
		// 2. Create chat_sessions table without foreign key constraint
		`CREATE TABLE IF NOT EXISTS chat_sessions (
			id SERIAL PRIMARY KEY,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_message_id INT
		);`,
		// 3. Create chat_messages table
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id SERIAL PRIMARY KEY,
			sender_id INT REFERENCES users(id) ON DELETE CASCADE,
			receiver_id INT REFERENCES users(id) ON DELETE CASCADE,
			message TEXT NOT NULL,
			timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			chat_session_id INT NOT NULL,
			read BOOLEAN NOT NULL DEFAULT FALSE,
			FOREIGN KEY (chat_session_id) REFERENCES chat_sessions(id) ON DELETE CASCADE
		);`,
		// 4. Create recommendations table
		`CREATE TABLE IF NOT EXISTS recommendations (
			user_id INT,
			recommendation_id INT,
			points INT,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (recommendation_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, recommendation_id)
		);`,
		// 5. Create connections table
		`CREATE TABLE IF NOT EXISTS connections (
			user_id INT,
			connection_id INT,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (connection_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, connection_id)
		);`,
		// 6. Create outgoing_requests table
		`CREATE TABLE IF NOT EXISTS outgoing_requests (
			user_id INT,
			receivers INT[] DEFAULT '{}',
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id)
		);`,
		// 7. Create incoming_requests table
		`CREATE TABLE IF NOT EXISTS incoming_requests (
			user_id INT,
			senders INT[] DEFAULT '{}',
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id)
		);`,
		// 8. Create black_list table
		`CREATE TABLE IF NOT EXISTS black_list (
			user_id INT,
			blacklisted INT[] DEFAULT '{}',
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id)
		);`,
		// 9. Create location table
		`CREATE TABLE IF NOT EXISTS location (
			user_id INT,
			location VARCHAR(100),
			radius INT,
			latitude DOUBLE PRECISION,
			longitude DOUBLE PRECISION,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id)
		);`,
		// 10. Create unread_messages table
		`CREATE TABLE IF NOT EXISTS unread_messages (
			user_id INT NOT NULL,
			chat_session_id INT NOT NULL,
			count INT NOT NULL DEFAULT 0,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (chat_session_id) REFERENCES chat_sessions(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, chat_session_id)
		);`,
		// 11. Create bio table
		`CREATE TABLE IF NOT EXISTS bio (
			user_id INT PRIMARY KEY,
			full_name VARCHAR(100),
			age INT,
			gender VARCHAR(50),
			pronouns VARCHAR(50),
			occupation VARCHAR(100),
			company VARCHAR(100),
			industry VARCHAR(100),
			education_level VARCHAR(100),
			alma_mater TEXT,
			languages_spoken TEXT,
			location VARCHAR(100),
			hometown VARCHAR(100),
			nationality VARCHAR(100),
			ethnicity VARCHAR(100),
			religious_affiliation VARCHAR(100),
			relationship_status VARCHAR(100),
			children BOOLEAN,
			pets TEXT,
			hobbies TEXT,
			favorite_books TEXT,
			favorite_movies TEXT,
			favorite_tv_shows TEXT,
			favorite_music_genres TEXT,
			favorite_sports TEXT,
			favorite_cuisines TEXT,
			dietary_preferences TEXT,
			travel_experience TEXT,
			bucket_list_destinations TEXT,
			professional_skills TEXT,
			certifications TEXT,
			awards_achievements TEXT,
			volunteer_experience TEXT,
			causes_passionate_about TEXT,
			political_views TEXT,
			personality_type VARCHAR(100),
			communication_style_preference VARCHAR(100),
			learning_style VARCHAR(100),
			life_goals TEXT,
			personal_motto TEXT,
			biggest_fear TEXT,
			greatest_strength TEXT,
			areas_for_personal_growth TEXT,
			role_models TEXT,
			favorite_quote TEXT,
			most_embarrassing_moment TEXT,
			proudest_accomplishment TEXT,
			ideal_weekend_activity TEXT,
			morning_or_night VARCHAR(50),
			social_media_handles TEXT,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS important_fields (
			user_id INT PRIMARY KEY,
			field_names TEXT[],
			FOREIGN KEY (user_id) REFERENCES users(id)
		);`,
	}

	for _, query := range queries {
		executeTableCreation(DB, query)
	}

	// Add the foreign key constraint for chat_sessions if it doesn't already exist
	if !constraintExists(DB, "chat_sessions", "fk_last_message_id") {
		alterQuery := `ALTER TABLE chat_sessions
					   ADD CONSTRAINT fk_last_message_id
					   FOREIGN KEY (last_message_id) REFERENCES chat_messages(id) ON DELETE SET NULL;`
		executeTableCreation(DB, alterQuery)
	}

	return nil
}

func executeTableCreation(DB *sql.DB, query string) {
	_, err := DB.Exec(query)
	if err != nil {
		internal.Logger.Fatalf("Failed to execute table creation query: %v", err)
	} else {
		internal.Logger.Printf("Successfully executed query: %s", query)
	}
}

func constraintExists(DB *sql.DB, tableName, constraintName string) bool {
	var exists bool
	query := `SELECT EXISTS (
		SELECT 1
		FROM information_schema.table_constraints
		WHERE table_name = $1 AND constraint_name = $2
	);`
	err := DB.QueryRow(query, tableName, constraintName).Scan(&exists)
	if err != nil {
		internal.Logger.Fatalf("Failed to check if constraint exists: %v", err)
	}
	return exists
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
