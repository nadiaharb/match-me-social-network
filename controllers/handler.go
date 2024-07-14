package controllers

import (
	"match-me-web/internal"
	"match-me-web/services"
	"net/http"
	"strings"
)

// main page
func MainPageHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./views/index.html")

}

func UserHandler(w http.ResponseWriter, r *http.Request) {
	// Properly trims API now from params.
	// Consider removing /api/ from routes as /api/ does not have any purpose so far
	//not gonna do it just cause im too lazy and it doesnt make any difference
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	parts := strings.Split(path, "/")
	internal.Logger.Printf("Received routing request @ UserHandler: %v", r.URL.Path)
	internal.Logger.Printf("Received routing request @ UserHandler after TRIM: %v", path)
	internal.Logger.Printf("Parts after /-split: %v", parts[:])
	switch r.Method {
	case http.MethodGet:
		handleGetRequest(w, r, parts)
	case http.MethodPut:
		handlePutRequest(w, r, parts)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleGetRequest(w http.ResponseWriter, r *http.Request, parts []string) {

	switch {
	// This route should not exist btw
	//Why this route shouldnt exist?

	case len(parts) == 2 && parts[1] == "":
		GetAllUsers(w, r)
	// No route requires all users. Individual users should not see all users.
	//We suppose to have a list of users so person can browse around and send requests
	//The user just willnot be able to see profile pages but he should be able to send friend requests

	case len(parts) == 2 && parts[0] == "users":
		userID, err := services.ConvertToInt(parts[1], w)
		if err != nil {
			internal.Logger.Println("Error:", err)
			return
		}
		GetUser(w, r, userID)
	case len(parts) == 1 && parts[0] == "me":
		GetMe(w, r)

	case len(parts) == 3:
		userID, err := services.ConvertToInt(parts[1], w)
		if err != nil {
			internal.Logger.Println("Error:", err)
			return
		}
		switch parts[2] {
		case "profile":
			GetUserProfile(w, r, userID)
		case "bio":
			GetUserBio(w, r, userID)
		case "connections":
			GetConnections(w, r, userID)
		case "fullbio":
			GetFullUserBio(w, r, userID)
		case "incominglist":
			GetIncomingList(w, r, userID)
		case "outgoinglist":
			GetOutgoingList(w, r, userID)
		case "blacklist":
			GetBlacklist(w, r, userID)
		case "location":
			GetUserLocation(w, r, userID)
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func handlePutRequest(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) != 3 {
		http.NotFound(w, r)
		return
	}
	userID, err := services.ConvertToInt(parts[1], w)
	if err != nil {
		internal.Logger.Println("Error:", err)
		return
	}

	switch parts[2] {
	case "profile":
		// should probably change this to accept ints for simplicity and clarity
		UpdateUserProfile(w, r, parts[1])
	case "bio":
		UpdateUserBio(w, r, userID)
	case "incominglist":
		HandleAcceptRequest(w, r, userID)
	case "outgoinglist":
		HandleOutgoingRequest(w, r, userID)
	case "incomingreq":
		internal.Logger.Printf("Handling incoming req via PUT req")
		HandleIncomingFriendRequest(w, r, userID)
	case "connections":
		HandleConnectionRequest(w, r, userID)
	case "recommendations":
		HandleRecommendationRequest(w, r, userID)
	case "blacklist":
		HandleBlacklistRequest(w, r, userID)
	case "location":
		UpdateUserLocation(w, r)
	default:
		http.NotFound(w, r)
	}
}
