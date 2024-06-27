package models

import "github.com/golang-jwt/jwt/v4"

// Chat implementation should be Real-Time

type User struct {
	ID              string
	Name            string
	ProfilePicture  string
	AboutMe         *string
	Bio             *string
	Email           *string // Use pointers to handle null values
	Password        string
	Recommendations []User
	Connections     []User
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}
