package models

import (
	"fmt"
	"match-me-web/db"

	"golang.org/x/crypto/bcrypt"
)

func (user *User) AddUser() error {
	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error hashing password: %v", err)
	}

	query := `
    INSERT INTO users (name, profile_picture, about_me, bio, email, password)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING id
    `

	var userID int
	err = db.DB.QueryRow(query,
		user.Name,
		user.ProfilePicture,
		user.AboutMe,
		user.Bio,
		user.Email,
		string(hashedPassword), // Use the hashed password
	).Scan(&userID)

	if err != nil {
		return fmt.Errorf("error inserting user into database: %v", err)
	}

	// Optionally, you can update the user's ID if you need it
	user.ID = userID

	return nil
}

func (user User) DeleteUser() error {
	query := `
	DELETE FROM users
	WHERE id=$1
	`
	_, err := db.DB.Exec(query, user.ID)
	if err != nil {
		return fmt.Errorf("error deleting user from database: %v", err)
	}
	return nil
}

// Should probably be refactored into separate functions.
// update bio, about me or profile pic
func (user User) UpdateUser(bio, about, profilePicture string) error {
	query := `
	UPDATE users
	SET bio = $2, about_me = $3, profile_picture = $4
	WHERE id = $1
	`
	_, err := db.DB.Exec(query, user.ID, bio, about, profilePicture)
	if err != nil {
		return fmt.Errorf("error updating user in database: %v", err)
	}
	return nil
}

// Idk, don't these guys need some sort of check to see if any
// recommendations/connections already exist?

// should be MODIFIED????
func (user User) AddRecommendation(recommendationID int) error {
	query := `
        INSERT INTO user_recommendations (user_id, recommendation_id)
        VALUES ($1, $2)
    `
	_, err := db.DB.Exec(query, user.ID, recommendationID)
	if err != nil {
		return fmt.Errorf("error adding recommendation to user: %v", err)
	}
	return nil
}

// should be MODIFIED????
func (user User) AddConnection(connectionID int) error {
	query := `
        INSERT INTO user_connections (user_id, connection_id)
        VALUES ($1, $2)
    `
	_, err := db.DB.Exec(query, user.ID, connectionID)
	if err != nil {
		return fmt.Errorf("error adding connection to user: %v", err)
	}
	return nil
}
