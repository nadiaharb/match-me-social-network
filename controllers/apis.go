package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"match-me-web/db"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"strconv"
)

/*

   /users/{id}: which returns the user's name and link to the profile picture.
   /users/{id}/profile: which returns the users "about me" type information.
   /users/{id}/bio: which returns the users biographical data (the data used to power recommendations).
   /me: which is a shortcut to /users/{id} for the authenticated user. You should also implement /me/profile and /me/bio.
   /recommendations: which returns a maximum of 10 recommendations, containing only the id and nothing else.
   /connections: which returns a list connected profiles, containing only the id and nothing else.


*/

func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {

	// Query to fetch all users
	query := "SELECT id, name, profile_picture, about_me, bio, email FROM users"
	rows, err := db.DB.Query(query)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to query users: %v", err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Slice to hold users
	var users []models.User

	// Iterate over rows
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Bio, &user.Email)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan user row: %v", err), http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Error iterating over user rows: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert users slice to JSON
	jsonResponse, err := json.Marshal(users)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal users to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetUserByIDHandler(w http.ResponseWriter, r *http.Request, userId string) {

	// Convert idStr to an integer
	userID, err := strconv.Atoi(userId)
	if err != nil {
		internal.Logger.Print("Invalid user id")
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	// Query to fetch user by ID
	// Removed email, as this is technically auth data
	query := `
		SELECT id, name, profile_picture, about_me, bio
		FROM users
		WHERE id = $1
	`
	row := db.DB.QueryRow(query, userID)

	// Initialize a user instance to hold the fetched user data
	var user models.User
	err = row.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Bio)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to fetch user: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// Convert user to JSON
	jsonResponse, err := json.Marshal(user)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal user to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

// /api/recommendations
func GetUserRecommendationsHandler(w http.ResponseWriter, r *http.Request, userIDStr string) {
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Query to fetch recommendations for the user from the database
	query := `
        SELECT u.id, u.name, u.profile_picture, u.about_me, u.bio, u.email
        FROM user_recommendations AS ur
        INNER JOIN users AS u ON ur.recommendation_id = u.id
        WHERE ur.user_id = $1
    `

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch recommendations for user ID %d: %v", userID, err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Slice to hold recommended users
	var recommendations []models.User

	// Iterate over rows
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Bio, &user.Email)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan recommendation row: %v", err), http.StatusInternalServerError)
			return
		}
		recommendations = append(recommendations, user)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Error iterating over recommendation rows: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert recommendations slice to JSON
	jsonResponse, err := json.Marshal(recommendations)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal recommendations to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

// /api/connections
func GetUserConnectionsHandler(w http.ResponseWriter, r *http.Request, userIDStr string) {
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Query to fetch connections for the user from the database
	query := `
        SELECT u.id, u.name, u.profile_picture, u.about_me, u.bio, u.email
        FROM user_connections AS uc
        INNER JOIN users AS u ON uc.connection_id = u.id
        WHERE uc.user_id = $1
    `

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch connections for user ID %d: %v", userID, err), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Slice to hold user connections
	var connections []models.User

	// Iterate over rows
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Bio, &user.Email)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to scan connection row: %v", err), http.StatusInternalServerError)
			return
		}
		connections = append(connections, user)
	}

	// Check for errors during rows iteration
	if err := rows.Err(); err != nil {
		http.Error(w, fmt.Sprintf("Error iterating over connection rows: %v", err), http.StatusInternalServerError)
		return
	}

	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(connections)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
