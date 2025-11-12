package utils

import (
	"time"
	"os"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(login, role string) (string, error) {
	claims := jwt.MapClaims{
		"login": login,
		"role":  role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}
