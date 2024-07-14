package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/internal"
	"match-me-web/models"
	"match-me-web/services"
	"net/http"
	"sort"
)

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserFromContext(w, r)
	if err != nil {
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	//black_list
	blacklisted, err := FetchBlackList(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	//connections
	connected, err := FetchConnections(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	//recommendations
	SettleRecommendations(user.ID)
	recommended, err := FetchRecommendations(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	// Aggregate excluded IDs (blacklisted, connected, and current user ID)
	excludedIds := make(map[int]bool)
	for _, id := range blacklisted.BlackListedIDs {
		excludedIds[id] = true
	}
	for _, conn := range connected {
		excludedIds[conn.ConnectionID] = true
	}
	for _, rec := range recommended {
		excludedIds[rec.RecommendationID] = true
	}
	excludedIds[user.ID] = true

	// Retrieve all users
	users, err := FetchAllUsers()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch users: %v", err), http.StatusInternalServerError)
		return
	}

	// Filter users to exclude those in excludedIds
	filteredUsers := make([]models.User, 0)
	for _, u := range users {
		if !excludedIds[u.ID] {
			filteredUsers = append(filteredUsers, u)
		}
	}

	// Convert filtered users slice to JSON
	jsonResponse, err := json.Marshal(filteredUsers)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal users to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

// UserHandler assistant
func GetUser(w http.ResponseWriter, r *http.Request, userID int) {
	user, err := FetchUser(userID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Create a response struct with only necessary fields
	// Could use User struct here instead, no?
	//Idk if u know the way to use User struct with only 3 fields u can modify the response
	response := struct {
		ID             int    `json:"id"`
		Name           string `json:"name"`
		ProfilePicture string `json:"profile_picture"`
	}{
		ID:             user.ID,
		Name:           user.Name,
		ProfilePicture: user.ProfilePicture,
	}

	// Convert response to JSON
	jsonResponse, err := json.Marshal(response)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal user to JSON: %v", err), http.StatusInternalServerError)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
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
		http.Error(w, fmt.Sprintf("Failed to marshal user to JSON: %v", err), http.StatusInternalServerError)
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
	SettleRecommendations(userID)
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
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
		http.Error(w, fmt.Sprintf("Failed to marshal recommendations to JSON: %v", err), http.StatusInternalServerError)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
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
		http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Create a map to hold non-empty fields
	bioMap := services.CreateNonEmptyBioMap(bio)
	if bioMap["user_id"] == 0 {
		bioMap["user_id"] = userID
	}
	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(bioMap)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if bio.UserID == 0 {
		bio.UserID = userID
	}
	// Convert connections slice to JSON
	jsonResponse, err := json.Marshal(bio)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal connections to JSON: %v", err), http.StatusInternalServerError)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	// Convert response to JSON
	jsonResponse, err := json.Marshal(location)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal location to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	// Set content-type and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonResponse)
}

// /me/ME functionality needs the logic to check user authorization
// We just reroute to GetUser and extract ID from ctx

// Since ctx values are retained as int IDs, I cannot use the original GetUser as this scrambles the data.

// Would need a specific JSON method or some other way to ensure 490 is not converted to ASCI and in turn via rune conversion to the letter Q for example
// HM, dont understand what previous comment means/This
// IS this function used even
func GetUserbyID(w http.ResponseWriter, r *http.Request, id int) {
	user, err := FetchUser(id)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Convert response to JSON
	jsonResponse, err := json.Marshal(user)
	if err != nil {
		internal.Logger.Printf("Failed to marshal %v to JSON", user)
		http.Error(w, fmt.Sprintf("Failed to marshal user to JSON: %v", err), http.StatusInternalServerError)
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
	GetUser(w, r, userID)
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
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(incoming_requests)
	if err != nil {
		http.Error(w, "Failed to marshal connections to JSON", http.StatusInternalServerError)
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func GetOutgoingList(w http.ResponseWriter, r *http.Request, userID int) {
	outgoing_requests, err := FetchOutgoingRequests(userID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(outgoing_requests)
	if err != nil {
		http.Error(w, "Failed to marshal connections to JSON", http.StatusInternalServerError)
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func GetBlacklist(w http.ResponseWriter, r *http.Request, userID int) {
	blacklist, err := FetchBlackList(userID)
	if err != nil {
		if err.Error() == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	jsonData, err := json.Marshal(blacklist)
	if err != nil {
		http.Error(w, "Failed to marshal blacklist to JSON", http.StatusInternalServerError)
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
