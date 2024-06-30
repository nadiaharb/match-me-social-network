package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"match-me-web/internal"
	"match-me-web/services"
	"net/http"
	"strconv"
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
	if len(parts) == 3 {
		GetAllUsers(w, r)
	} else if len(parts) == 4 {
		GetUser(w, r, parts[3])
	} else if len(parts) == 5 {
		switch parts[4] {
		case "profile":
			GetUserProfile(w, r, parts[3])
		case "bio":
			log.Print("bio to be implemented")
		case "recommendations":
			GetRecommendations(w, r, parts[3])
		case "connections":
			GetConnections(w, r, parts[3])
		default:
			http.NotFound(w, r)
		}
	} else {
		http.NotFound(w, r)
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
	if !IsAuthorized(id) {
		http.Error(w, "Unauthorized", http.StatusNotFound)
		return
	}
	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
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
		NAME           string `json:"name"`
		ProfilePicture string `json:"profile_picture"`
	}{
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

func GetUserProfile(w http.ResponseWriter, r *http.Request, id string) {
	//Or use middleware
	if !IsAuthorized(id) {
		http.Error(w, "Unauthorized", http.StatusNotFound)
		return
	}
	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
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

func GetRecommendations(w http.ResponseWriter, r *http.Request, id string) {
	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	recommendations, err := FetchRecommendations(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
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

func GetConnections(w http.ResponseWriter, r *http.Request, id string) {
	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	connections, err := FetchConnections(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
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

func GetUserBio(w http.ResponseWriter, r *http.Request, id string) {
	userID := r.Header.Get("UserID")

	bio, err := services.FetchUserBio(userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(bio)
}

// /me/
func GetMe(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	log.Print("Got user id")
	user, err := services.FetchUser(userID)
	if err != nil {
		log.Printf("ERROR!")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func GetMeProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	profile, err := services.FetchUserProfile(userID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(profile)
}

func GetMeBio(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	bio, err := services.FetchUserBio(userID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(bio)
}

func GetMeRecommendations(w http.ResponseWriter, r *http.Request, id string) {
	recommendations, err := services.FetchRecommendations(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(recommendations)
}

func GetMeConnections(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	internal.Logger.Printf("UserID: %v", userID)
	connections, err := services.FetchConnections(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(connections)
}

// add logic to check if user logged
func IsAuthorized(id string) bool {
	return true
}
