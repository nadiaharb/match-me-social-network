package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/internal"
	"match-me-web/services"
	"net/http"
	"strings"
)

// main page
func MainPageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./views/index.html")

}

// /users/
func UserHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	parts := strings.Split(path, "/")

	switch r.Method {
	case http.MethodGet:
		if len(parts) == 3 && parts[2] == "users" {
			GetAllUsers(w, r)
		} else if len(parts) == 4 {
			GetUser(w, r, parts[3])
		} else if len(parts) == 5 {
			userID, err := services.ConvertToInt(parts[3], w)
			if err != nil {
				internal.Logger.Println("Error:", err)
				return
			}
			switch parts[4] {
			case "profile":
				GetUserProfile(w, r, userID)
			case "bio":
				GetUserBio(w, r, userID)
			case "recommendations":
				GetRecommendations(w, r, userID)
			case "connections":
				GetConnections(w, r, userID)
			case "fullrecs":
				GetFullRecs(w, r, userID)
			case "fullcons":
				GetFullCons(w, r, userID)
			case "fullbio":
				GetFullUserBio(w, r, userID)
			case "incominglist":
				GetIncomingList(w, r, userID)
			case "outgoinglist":
				GetOutgoingList(w, r, userID)
			case "blacklist":
				fmt.Println("get BL")
				GetBlacklist(w, r, userID)
			default:
				http.NotFound(w, r)
			}
		} else if len(parts) == 2 && parts[1] == "me" {
			GetMe(w, r)
		} else if len(parts) == 3 {
			switch parts[2] {
			case "profile":
				GetMeProfile(w, r)
			case "bio":
				GetMeBio(w, r)
			case "recommendations":
				GetMeRecommendations(w, r)
			case "connections":
				GetMeConnections(w, r)

			}
		} else {
			http.NotFound(w, r)
		}
	case http.MethodPut:
		if len(parts) == 5 {
			userID, err := services.ConvertToInt(parts[3], w)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			switch parts[4] {
			case "profile":
				UpdateUserProfile(w, r, parts[3])
			case "bio":
				UpdateUserBio(w, r, userID)
			case "incominglist":
				HandleAcceptRequest(w, r, userID)
			case "outgoinglist":

				HandleOutgoingRequest(w, r, userID)
			case "incomingreq":
				HandleIncomingFriendRequest(w, r, userID)
			case "connections":
				HandleConnectionRequest(w, r, userID)
			case "blacklist":
				fmt.Println("Put BLACKLIST")
			case "recommendations":
				HandleRecommendationRequest(w, r, userID)
			}

		}
	}
}

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	// Retrieve all users
	users, err := FetchAllUsers()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch users: %v", err), http.StatusInternalServerError)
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

// UserHandler assistant
func GetUser(w http.ResponseWriter, r *http.Request, id string) {
	/*
		userID := r.Header.Get("UserID")
		if userID != id {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	*/
	//add logic to check if user logged Or we can use middleware
	userID, err := services.ConvertToInt(id, w)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	user, err := FetchUser(userID)
	if err != nil {
		if err.Error() == "User not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Create a response struct with only necessary fields
	response := struct {
		ID             int    `json:"id"`
		NAME           string `json:"name"` // Is there any reason NAME is capitalized instead of using Name?
		ProfilePicture string `json:"profile_picture"`
	}{
		ID:             user.ID,
		NAME:           user.Name,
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
		if err.Error() == "User not found" {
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

func GetRecommendations(w http.ResponseWriter, r *http.Request, userID int) {
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		if err.Error() == "User not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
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

func GetConnections(w http.ResponseWriter, r *http.Request, userID int) {
	connections, err := FetchConnections(userID)
	if err != nil {
		if err.Error() == "User not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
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

func GetUserBio(w http.ResponseWriter, r *http.Request, userID int) {

	//userID := r.Header.Get("UserID")

	bio, err := FetchUserBio(userID)
	if err != nil {
		if err.Error() == "User not found" {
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

	//userID := r.Header.Get("UserID")

	bio, err := FetchUserBio(userID)
	if err != nil {
		if err.Error() == "User not found" {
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

// /me/ME functionality needs the logic to check user authorization
// We just reroute to GetUser and extract ID from ctx
func GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtx).(int)
	internal.Logger.Printf("Ctx values: %v", userID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	GetUser(w, r, string(userID))
}

func GetMeProfile(w http.ResponseWriter, r *http.Request) {
	//userIDStr := r.Header.Get("UserID")
	userIDStr := "1"
	userID, err := services.ConvertToInt(userIDStr, w)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	GetUserProfile(w, r, userID)
}

func GetMeBio(w http.ResponseWriter, r *http.Request) {
	//userID := r.Header.Get("UserID")
	userIDStr := "1"
	userID, err := services.ConvertToInt(userIDStr, w)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	GetUserBio(w, r, userID)
}

func GetMeRecommendations(w http.ResponseWriter, r *http.Request) {
	//userID := r.Header.Get("UserID")
	userIDStr := "1"
	userID, err := services.ConvertToInt(userIDStr, w)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	GetRecommendations(w, r, userID)
}

func GetMeConnections(w http.ResponseWriter, r *http.Request) {
	//userID := r.Header.Get("UserID")
	userIDStr := "1"
	userID, err := services.ConvertToInt(userIDStr, w)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	GetConnections(w, r, userID)
}

// get full info of recommended users
func GetFullRecs(w http.ResponseWriter, r *http.Request, userID int) {
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		if err.Error() == "User not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	var fullRecs []map[string]interface{}

	for _, rec := range recommendations {
		// Fetch recommended user details
		recommendedUser, err := FetchUser(rec.RecommendationID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error fetching recommended user %d: %v", rec.RecommendationID, err), http.StatusInternalServerError)
			return
		}

		// Create map for full recommendation response
		fullRec := map[string]interface{}{
			"recommended_user": recommendedUser,
		}

		fullRecs = append(fullRecs, fullRec)
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(fullRecs)
	if err != nil {
		http.Error(w, "Failed to marshal recommendations to JSON", http.StatusInternalServerError)
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// get full info of connected users
func GetFullCons(w http.ResponseWriter, r *http.Request, userID int) {
	connections, err := FetchConnections(userID)
	if err != nil {
		errorMessage := services.ExtractErrorMessage(err)
		if errorMessage == "user not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	var fullCons []map[string]interface{}

	for _, con := range connections {
		// Fetch recommended user details
		connectedUser, err := FetchUser(con.ConnectionID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error fetching recommended user %d: %v", con.ConnectionID, err), http.StatusInternalServerError)
			return
		}

		// Create map for full recommendation response
		fullCon := map[string]interface{}{
			"connected_user": connectedUser,
		}

		fullCons = append(fullCons, fullCon)
	}

	// Convert full recommendations to JSON
	jsonData, err := json.Marshal(fullCons)
	if err != nil {
		http.Error(w, "Failed to marshal connections to JSON", http.StatusInternalServerError)
		return
	}

	// Set content type and send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func GetIncomingList(w http.ResponseWriter, r *http.Request, userID int) {
	incoming_requests, err := FetchIncomingRequests(userID)
	if err != nil {
		if err.Error() == "User not found" {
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
		if err.Error() == "User not found" {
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
		if err.Error() == "User not found" {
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
