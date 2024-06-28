package db

import (
	"fmt"
	"match-me-web/models"
)

func CreateTables() error {
	query := `CREATE TABLE IF NOT EXISTS users(
	id SERIAL PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	profile_picture VARCHAR(255),
	about_me TEXT,
	bio TEXT,
	email VARCHAR(100) UNIQUE,
	password VARCHAR(255) NOT NULL
	);
	 CREATE TABLE IF NOT EXISTS user_recommendations (
            user_id INT,
            recommendation_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id),
            FOREIGN KEY (recommendation_id) REFERENCES users(id)
        );

        CREATE TABLE IF NOT EXISTS user_connections (
            user_id INT,
            connection_id INT,
            FOREIGN KEY (user_id) REFERENCES users(id),
            FOREIGN KEY (connection_id) REFERENCES users(id)
        );
	`
	//fmt.Print(DB)
	_, err := DB.Exec(query)
	if err != nil {
		return fmt.Errorf("error creating users table: %v", err)
	}
	return nil
}

func AddUser(user models.User) error {
	query := `
	INSERT INTO users (name,profile_picture, about_me, bio, email, password)
	VALUES ($1,$2,$3,$4,$5,$6)
	RETURNING id
	`
	var userID int
	err := DB.QueryRow(query,
		user.Name,
		user.ProfilePicture,
		user.AboutMe,
		user.Bio,
		user.Email,
		user.Password,
	).Scan(&userID)
	if err != nil {
		return fmt.Errorf("error inserting user into database: %v", err)
	}
	user.ID = userID
	return nil
}

func DeleteUser(userID int) error {
	query := `
	DELETE FROM users
	WHERE id=$1
	`
	_, err := DB.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("error deleting user from database: %v", err)
	}
	return nil
}

// update bio, about me or profile pic
func UpdateUser(userID int, bio, about, profilePicture string) error {
	query := `
	UPDATE users
	SET bio = $2, about_me = $3, profile_picture = $4
	WHERE id = $1
	`
	_, err := DB.Exec(query, userID, bio, about, profilePicture)
	if err != nil {
		return fmt.Errorf("error updating user in database: %v", err)
	}
	return nil
}

// should be MODIFIED????
func AddRecommendation(userID, recommendationID int) error {
	query := `
        INSERT INTO user_recommendations (user_id, recommendation_id)
        VALUES ($1, $2)
    `
	_, err := DB.Exec(query, userID, recommendationID)
	if err != nil {
		return fmt.Errorf("error adding recommendation to user: %v", err)
	}
	return nil
}

// should be MODIFIED????
func AddConnection(userID, connectionID int) error {
	query := `
        INSERT INTO user_connections (user_id, connection_id)
        VALUES ($1, $2)
    `
	_, err := DB.Exec(query, userID, connectionID)
	if err != nil {
		return fmt.Errorf("error adding connection to user: %v", err)
	}
	return nil
}
