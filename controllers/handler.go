package controllers

import (
	"encoding/json"
	"log"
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

	if len(parts) == 1 {
		GetUser(w, r, parts[0])
	} else if len(parts) == 2 {
		switch parts[1] {
		case "profile":
			GetUserProfile(w, r, parts[0])
		case "bio":
			GetUserBio(w, r, parts[0])
		default:
			http.NotFound(w, r)
		}
	} else {
		http.NotFound(w, r)
	}
}

// UserHandler assistant
func GetUser(w http.ResponseWriter, r *http.Request, id string) {
	userID := r.Header.Get("UserID")
	if userID != id {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := services.FetchUser(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

func GetUserProfile(w http.ResponseWriter, r *http.Request, id string) {
	userID := r.Header.Get("UserID")

	profile, err := services.FetchUserProfile(userID, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(profile)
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

func GetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	recommendations, err := services.FetchRecommendations(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(recommendations)
}

func GetConnections(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("UserID")
	internal.Logger.Printf("UserID: %v", userID)
	connections, err := services.FetchConnections(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(connections)
}
