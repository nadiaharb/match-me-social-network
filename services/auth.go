package services

import (
	"database/sql"
	"errors"
	"match-me-web/models"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var jwtKey = []byte("your_secret_key")

func GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := db.QueryRow("SELECT id, name, email, password, profile_picture FROM users WHERE email = $1", email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.ProfilePicture)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

func CreateUser(user *models.User) error {
	_, err := db.Exec("INSERT INTO users (name, email, password, profile_picture) VALUES ($1, $2, $3, $4)", user.Name, user.Email, user.Password, user.ProfilePicture)
	return err
}

func GenerateJWT(user *models.User) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &models.Claims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
