package controllers

import (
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

func UserHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/users/")
	parts := strings.Split(path, "/")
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
	case len(parts) == 4 && parts[3] == "": //IS IT CORRECT?
		GetAllUsers(w, r)
	case len(parts) == 2 && parts[1] == "me":
		GetMe(w, r)
	case len(parts) == 4:
		userID, err := services.ConvertToInt(parts[3], w)
		if err != nil {
			internal.Logger.Println("Error:", err)
			return
		}
		GetUser(w, r, userID)
	case len(parts) == 5:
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
			fmt.Println("location get")
			GetUserLocation(w, r, userID)
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func handlePutRequest(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) != 5 {
		http.NotFound(w, r)
		return
	}
	userID, err := services.ConvertToInt(parts[3], w)
	if err != nil {
		internal.Logger.Println("Error:", err)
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
	case "recommendations":
		HandleRecommendationRequest(w, r, userID)
	case "blacklist":
		HandleBlacklistRequest(w, r, userID)
	case "location":
		fmt.Println("location put")
	default:
		http.NotFound(w, r)
	}
}
