package models

import (
	"fmt"
	"match-me-web/db"
)

func (user *User) AddUser() error {
	// Hash the password

	query := `
    INSERT INTO users (name, profile_picture, about_me, email, password)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING id
    `

	var userID int
	err := db.DB.QueryRow(query,
		user.Name,
		user.ProfilePicture,
		user.AboutMe,
		user.Email,
		user.Password, // Use the hashed password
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
func (user *User) UpdateUser(userID int, name, aboutMe, profilePicture string) error {
	query := `
        UPDATE users
        SET name = $2, about_me = $3, profile_picture = $4
        WHERE id = $1
    `
	_, err := db.DB.Exec(query, userID, name, aboutMe, profilePicture)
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
        SELECT COUNT(*)
        FROM user_recommendations
        WHERE user_id = $1 AND recommendation_id = $2
    `
	var count int
	err := db.DB.QueryRow(query, user.ID, recommendationID).Scan(&count)
	if err != nil {
		return fmt.Errorf("error checking existing recommendation: %v", err)
	}

	if count > 0 {
		return fmt.Errorf("recommendation already exists for user %d", user.ID)
	}

	insertQuery := `
        INSERT INTO user_recommendations (user_id, recommendation_id)
        VALUES ($1, $2)
    `
	_, err = db.DB.Exec(insertQuery, user.ID, recommendationID)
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
