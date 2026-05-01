package main

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretCey = []byte("secret-cay")

func Create_Tocen(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodES256,
		jwt.MapClaims{
			"username": username,
			"exp":      time.Now().Add(time.Hour * 24).Unix(),
		},
	)
	tokenString, err := token.SignedString(secretCey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
func main() {

}
