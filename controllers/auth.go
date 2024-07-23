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
		Secure:   false, // Set to true in production
		Path:     "/",   // Ensure the cookie is available on all paths
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token":  token,
		"userID": user.ID,
	})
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

// /api/logout
// No real conditional checks here, this is just used for clearing the existing token basically
func Logout(w http.ResponseWriter, r *http.Request) {
	internal.Logger.Printf("Logout called!")

	// Clear the token cookie by setting it with an expiration date in the past
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour), // Set expiration in the past to delete the cookie
		HttpOnly: true,
		Secure:   true, // Set to true in production
		Path:     "/",  // Ensure the cookie is available on all paths
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Successfully logged out",
	})
}

// /api/validate-token
func ValidateToken(w http.ResponseWriter, r *http.Request) {
	internal.Logger.Print("Validate Token called!")
	// Get the token from the cookie
	cookie, err := r.Cookie("token")
	if err != nil {
		internal.Logger.Printf("Error encountered when getting cookie!")
		if err == http.ErrNoCookie {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	tokenStr := cookie.Value

	// Parse the JWT token
	token, err := jwt.ParseWithClaims(tokenStr, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	internal.Logger.Print("JWT parsed")

	if err != nil {
		if err == jwt.ErrSignatureInvalid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	if !token.Valid {
		internal.Logger.Print("Token invalid")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Extract the claims
	claims, ok := token.Claims.(*models.Claims)
	internal.Logger.Print("Claims extracted")
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Respond with the user ID
	response := map[string]interface{}{
		"userID": claims.UserID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ValidateJWTForChat validates the JWT for WebSocket chat sessions
func ValidateJWTForChat(tokenStr string) (*models.Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*models.Claims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, fmt.Errorf("invalid token")
	}
}
