package controllers

import (
	"encoding/json"
	"fmt"
	"match-me-web/internal"
	"match-me-web/models"
	"match-me-web/services"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("your_secret_key")

// /api/login
func Login(w http.ResponseWriter, r *http.Request) {
	internal.Logger.Printf("Login called!")
	var credentials models.Credentials
	err := json.NewDecoder(r.Body).Decode(&credentials)
	if err != nil {
		internal.Logger.Printf("Error decoding credentials: %v", err)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := services.GetUserByEmail(credentials.Email)
	if err != nil {
		internal.Logger.Printf("Error fetching user by email: %v", err)
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password))
	internal.Logger.Printf("Comparing db hash: %v with credentials.Password: %v", []byte(user.Password), []byte(credentials.Password))
	if err != nil {
		internal.Logger.Printf("Invalid password: %v", err)
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	// Generate JWT token and return to the client
	token, err := services.GenerateJWT(user)
	if err != nil {
		internal.Logger.Printf("Error generating JWT: %v", err)
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true, // Set to true in production
		Path:     "/",  // Ensure the cookie is available on all paths
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

// /api/register
func Register(w http.ResponseWriter, r *http.Request) {
	var newUser models.User
	err := json.NewDecoder(r.Body).Decode(&newUser)
	internal.Logger.Printf("newUser: %v", newUser)
	if err != nil {
		internal.Logger.Printf("Error decoding newUser: %v", err)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Check if user already exists
	existingUser, _ := services.GetUserByEmail(newUser.Email)
	if existingUser != nil {
		internal.Logger.Print("User already exists")
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), bcrypt.DefaultCost)
	internal.Logger.Printf("Hashed password: %v", hashedPassword)
	if err != nil {
		internal.Logger.Printf("Error hashing password: %v", err)
		http.Error(w, "Could not hash password", http.StatusInternalServerError)
		return
	}
	newUser.Password = string(hashedPassword)

	// Save the user to the database
	err = newUser.AddUser()
	if err != nil {
		internal.Logger.Printf("Error adding user to the database: %v", err)
		http.Error(w, "Could not create user", http.StatusInternalServerError)
		return
	}

	// Generate JWT token for the new user
	token, err := services.GenerateJWT(&newUser)
	fmt.Print("Token generated: ", token)
	if err != nil {
		internal.Logger.Printf("Error generating JWT: %v", err)
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	// Set the token as a cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true, // Set to true in production
		Path:     "/",  // Ensure the cookie is available on all paths
	})

	// Return the token in the response body as well
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func ValidateToken(w http.ResponseWriter, r *http.Request) {
	var requestBody struct {
		Token string `json:"token"`
	}
	err := json.NewDecoder(r.Body).Decode(&requestBody)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	token, err := jwt.ParseWithClaims(requestBody.Token, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		internal.Logger.Printf("Parsed with claims??")
		return jwtKey, nil
	})

	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	if !token.Valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
}
