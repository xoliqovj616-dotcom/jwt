package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretcey = []byte("secretcey")

func Creatoken(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenstring, err := token.SignedString(secretcey)
	if err != nil {
		fmt.Println("xatolik", err)
	}

	return tokenstring, nil
}
func main() {
	token, err := Creatoken("jamshid")
	if err != nil {
		fmt.Println("xatolik", err)
	}
	fmt.Println("sizning tokeningiz", token)
}
