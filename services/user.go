package services

import (
	"database/sql"
	"log"
	"match-me-web/db"
	"match-me-web/models"

	_ "github.com/lib/pq"
)

// FetchUser fetches the basic user info along with profile, bio, recommendations, and connections.
func FetchUser(id string) (*models.User, error) {
	user := &models.User{}
	err := db.DB.QueryRow("SELECT id, name, profile_picture FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.ProfilePicture)
	if err != nil {
		return nil, err
	}

	// Fetch profile
	var aboutMe sql.NullString
	err = db.DB.QueryRow("SELECT about_me FROM profiles WHERE user_id = $1", id).Scan(&aboutMe)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if aboutMe.Valid {
		user.AboutMe = &aboutMe.String
	}

	// Fetch bio
	var bio sql.NullString
	err = db.DB.QueryRow("SELECT data FROM bios WHERE user_id = $1", id).Scan(&bio)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if bio.Valid {
		user.Bio = &bio.String
	}

	recommendations, err := FetchRecommendations(id)
	if err != nil {
		return nil, err
	}
	//user.Recommendations = recommendations
	log.Print(recommendations)

	connections, err := FetchConnections(id)
	if err != nil {
		return nil, err
	}
	//user.Connections = connections
	log.Print(connections)
	return user, nil
}

// UpdateUser uses the User.UpdateUser method from the models layer
func UpdateUser(user *models.User, bio, about, profilePicture string) error {
	return user.UpdateUser(bio, about, profilePicture)
}

// DeleteUser uses the User.DeleteUser method from the models layer
func DeleteUser(user *models.User) error {
	return user.DeleteUser()
}

// FetchUserProfile fetches the profile information for a specific user.
func FetchUserProfile(requestingUserID, profileUserID string) (*string, error) {
	if !canViewProfile(requestingUserID, profileUserID) {
		return nil, sql.ErrNoRows
	}

	var aboutMe sql.NullString
	err := db.DB.QueryRow("SELECT about_me FROM profiles WHERE user_id = $1", profileUserID).Scan(&aboutMe)
	if err != nil {
		return nil, err
	}
	if aboutMe.Valid {
		return &aboutMe.String, nil
	}
	return nil, nil
}

// FetchUserBio fetches the bio information for a specific user.
// FetchUserBio fetches the bio information for a specific user.
func FetchUserBio(requestingUserID, bioUserID string) (*string, error) {
	if !canViewProfile(requestingUserID, bioUserID) {
		return nil, sql.ErrNoRows
	}

	var bio sql.NullString
	err := db.DB.QueryRow("SELECT data FROM bios WHERE user_id = $1", bioUserID).Scan(&bio)
	if err != nil {
		return nil, err
	}
	if bio.Valid {
		return &bio.String, nil
	}
	return nil, nil
}

func FetchRecommendations(userID string) ([]models.User, error) {
	rows, err := db.DB.Query("SELECT users.id, users.name, users.profile_picture FROM recommendations JOIN users ON recommendations.user_id = users.id WHERE recommendations.user_id = $1 LIMIT 10", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recommendations []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture); err != nil {
			return nil, err
		}
		recommendations = append(recommendations, user)
	}

	return recommendations, nil
}

func FetchConnections(userID string) ([]models.User, error) {
	rows, err := db.DB.Query("SELECT users.id, users.name, users.profile_picture FROM connections JOIN users ON connections.connected_user_id = users.id WHERE connections.user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture); err != nil {
			return nil, err
		}
		connections = append(connections, user)
	}

	return connections, nil
}

// canViewProfile checks if a profile can be viewed by the requesting user.
func canViewProfile(requestingUserID, profileUserID string) bool {
	if requestingUserID == profileUserID {
		return true
	}

	var count int
	// Check if there's a recommendation
	err := db.DB.QueryRow("SELECT COUNT(*) FROM recommendations WHERE user_id = $1 AND recommended_user_id = $2", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking recommendations: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	// Check if there's an outstanding connection request
	err = db.DB.QueryRow("SELECT COUNT(*) FROM connections WHERE user_id = $1 AND connected_user_id = $2", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking connections: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	// Check if they are already connected
	err = db.DB.QueryRow("SELECT COUNT(*) FROM connections WHERE user_id = $1 AND connected_user_id = $2 AND accepted = TRUE", requestingUserID, profileUserID).Scan(&count)
	if err != nil {
		log.Printf("Error checking connections: %v", err)
		return false
	}
	if count > 0 {
		return true
	}

	return false
}
