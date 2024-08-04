package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/db"
	errors_middleware "match-me-web/errorsMiddleware"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"
	"sort"
)

func GetAllUsers() ([]models.User, error) {
	// Define the query to get all users
	query := `
		SELECT id, name, profile_picture, about_me, email, password
		FROM users
	`

	// Execute the query
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error executing query: %w", err)
	}
	defer rows.Close()

	// Prepare a slice to hold the user data
	var users []models.User

	// Iterate through the rows
	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.ID, &user.Name, &user.ProfilePicture, &user.AboutMe, &user.Email, &user.Password)
		if err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}
		users = append(users, user)
	}

	// Check for errors from iterating over rows
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}
	fmt.Println(users)
	return users, nil
}

// UserHandler assistant
func GetUser(w http.ResponseWriter, r *http.Request, userID int) {
	userFromContextID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	if userFromContextID == userID {
		GetMe(w, r)
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	response := struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		ProfilePicture string `json:"profile_picture"`
	}{
		ID:             user.ID,
		Name:           user.Name,
		ProfilePicture: "http://localhost:8080" + user.ProfilePicture,
	}

	// Convert response to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal user to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)

}

func GetUserProfile(w http.ResponseWriter, r *http.Request, userID int) {
	user, err := FetchUser(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	aboutMe := ""
	if user.AboutMe != nil {
		aboutMe = *user.AboutMe
	}
	// Create a response struct with only necessary fields
	response := struct {
		ID      int    `json:"id"`
		AboutMe string `json:"about_me"`
	}{
		ID:      user.ID,
		AboutMe: aboutMe,
	}
	// Convert response to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal user to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	//SettleRecommendations(userID) =update recs
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	// Sort recommendations by points in descending order
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].Points > recommendations[j].Points
	})
	response := map[string]interface{}{
		"user_id":               userID,
		"recommended_users_ids": []int{},
	}

	for _, rec := range recommendations {
		response["recommended_users_ids"] = append(response["recommended_users_ids"].([]int), rec.RecommendationID)
	}
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal recommendations to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal recommendations to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetConnections(w http.ResponseWriter, r *http.Request, userID int) {
	connections, err := FetchConnections(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	// Aggregate the connections
	response := map[string]interface{}{
		"user_id":             userID,
		"connected_users_ids": []int{},
	}

	for _, connection := range connections {
		response["connected_users_ids"] = append(response["connected_users_ids"].([]int), connection.ConnectionID)
	}

	// Convert response map to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal connections to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetUserBio(w http.ResponseWriter, r *http.Request, userID int) {
	bio, err := FetchUserBio(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	// Create a map to hold non-empty fields
	bioMap := models.CreateNonEmptyBioMap(bio)
	if bioMap["user_id"] == 0 {
		bioMap["user_id"] = userID
	}
	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(bioMap)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal bio to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetFullUserBio(w http.ResponseWriter, r *http.Request, userID int) {
	bio, err := FetchUserBio(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	if bio.UserID == 0 {
		bio.UserID = userID
	}
	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(bio)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal bio to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetUserLocation(w http.ResponseWriter, r *http.Request, userID int) {
	location, err := FetchUserLocation(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	// Convert response to JSON
	jsonResponse, err := json.Marshal(location)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal location to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal location to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetUserbyID(w http.ResponseWriter, r *http.Request, id int) {
	user, err := FetchUser(id)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	// Convert response to JSON
	jsonResponse, err := json.Marshal(user)
	if err != nil {
		internal.Logger.Printf("Failed to marshal %v to JSON", user)
		//http.Error(w, fmt.Sprintf("Failed to marshal user to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal user to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)

}

func GetMe(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	email, err := FetchUserEmail(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	user.Email = email
	response := struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		ProfilePicture string `json:"profile_picture"`
		Email          string `json:"email"`
	}{
		ID:             user.ID,
		Name:           user.Name,
		ProfilePicture: "http://localhost:8080" + user.ProfilePicture,
		Email:          user.Email,
	}

	// Convert response to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal user to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

func GetMeProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	GetUserProfile(w, r, userID)
}
func GetMeLocation(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	GetUserLocation(w, r, userID)
}
func GetMeBio(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	GetUserBio(w, r, userID)
}

func GetMeConnections(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}

	GetConnections(w, r, userID)
}

func GetMeBlackList(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	GetBlacklist(w, r, userID)
}

func GetIncomingList(w http.ResponseWriter, r *http.Request, userID int) {
	incoming_requests, err := FetchIncomingRequests(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(incoming_requests)
	if err != nil {
		//http.Error(w, "Failed to marshal connections to JSON", http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal incoming list to JSON: %v", err))
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func GetOutgoingList(w http.ResponseWriter, r *http.Request, userID int) {
	userContextID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	if userContextID != userID {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	outgoing_requests, err := FetchOutgoingRequests(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(outgoing_requests)
	if err != nil {
		//http.Error(w, "Failed to marshal connections to JSON", http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal outgoing list to JSON: %v", err))
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func GetBlacklist(w http.ResponseWriter, r *http.Request, userID int) {
	//show bl only user BL
	userContextID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	if userContextID != userID {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	blacklist, err := FetchBlackList(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	jsonData, err := json.Marshal(blacklist)
	if err != nil {
		//http.Error(w, "Failed to marshal blacklist to JSON", http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal blacklist to JSON: %v", err))
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// helper function to get user id from Context
func GetUserFromContext(w http.ResponseWriter, r *http.Request) (int, error) {
	claims, ok := r.Context().Value(userCtx).(*models.Claims)
	if !ok {
		internal.Logger.Printf("Invalid context: %v", w)
		http.Error(w, "Unauthorized: Invalid context", http.StatusUnauthorized)
		return 0, fmt.Errorf("unauthorized: invalid context")
	}
	return claims.UserID, nil
}

// check if user allowed to view profile page
func ValidateProfileView(w http.ResponseWriter, r *http.Request, requestedProfileId int) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("unauthorized %v", err))
		return
	}
	if userID == requestedProfileId {
		w.WriteHeader(http.StatusOK)
		//w.Write([]byte("Authorized"))
		w.Header().Set("X-Auth-Status", "Authorized")
		return
	}
	connections, err := FetchConnections(userID)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to fetch connections %v", err))
		return
	}

	incomingRequests, err := FetchIncomingRequests(userID)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to fetch incoming list %v", err))
		return
	}

	for _, connection := range connections {
		if connection.ConnectionID == requestedProfileId {
			w.WriteHeader(http.StatusOK)
			//w.Write([]byte("Authorized"))
			w.Header().Set("X-Auth-Status", "Authorized")
			return
		}
	}

	for _, request := range incomingRequests.SendersIDs {
		if request == requestedProfileId {
			w.WriteHeader(http.StatusOK)
			//w.Write([]byte("Authorized"))
			w.Header().Set("X-Auth-Status", "Authorized")
			return
		}
	}
	/*
		err = SettleRecommendations(userID)
		if err != nil {
			errors_middleware.HandleError(w, fmt.Errorf("failed to settle recommendations %v", err))
			return
		}
	*/
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to fetch recommendations %v", err))
		return
	}

	for _, recommendation := range recommendations {
		if recommendation.RecommendationID == requestedProfileId {
			w.WriteHeader(http.StatusOK)
			//w.Write([]byte("Authorized"))
			w.Header().Set("X-Auth-Status", "Authorized")
			return
		}
	}

	errors_middleware.HandleError(w, fmt.Errorf("unauthorized %v", err))
	w.Header().Set("X-Auth-Status", "Unauthorized")
}

func GetImportantFields(w http.ResponseWriter, r *http.Request, userID int) {

	importantFields, err := FetchImportantFields(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	jsonData, err := json.Marshal(importantFields)
	if err != nil {
		//http.Error(w, "Failed to marshal blacklist to JSON", http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal important fields to JSON: %v", err))
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)

}

func GetChats(w http.ResponseWriter, r *http.Request, userID int) {

	chats, err := models.GetChatSessionsByUser(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}
	jsonData, err := json.Marshal(chats)
	if err != nil {
		//http.Error(w, "Failed to marshal blacklist to JSON", http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal chats to JSON: %v", err))
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)

}

func GetChatsWithNotifications(w http.ResponseWriter, r *http.Request, userID int) {
	chats, err := models.GetSortedChatSessionsByRecentActivity(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	jsonData, err := json.Marshal(chats)
	if err != nil {
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal chats to JSON: %v", err))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	//w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func UpdateRecommendations(w http.ResponseWriter, r *http.Request) {

	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	SettleRecommendations(userID)
	GetRecommendations(w, r)
}

func GetFullUserSearchBio(w http.ResponseWriter, r *http.Request, userID int) {
	bio, err := FetchUserSearchBio(userID)
	if err != nil {
		errors_middleware.HandleError(w, err)
		return
	}

	if bio.UserID == 0 {
		bio.UserID = userID
	}
	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(bio)
	if err != nil {
		//http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
		errors_middleware.HandleError(w, fmt.Errorf("failed to marshal bio to JSON: %v", err))
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	//w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}
