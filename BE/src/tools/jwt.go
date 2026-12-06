package tools

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte("secretkey")

type Claims struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Id       string `json:"id"`
	jwt.RegisteredClaims
}

// Generate JWT token with userID, username, and email
func GenerateToken(id string) (string, error) {
	expirationTime := time.Now().Add(72 * time.Hour) // Token expires in 3 days
	claims := &Claims{
		Id: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "claim",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// Validate the JWT token and retrieve claims
func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}
	return claims, nil
}
