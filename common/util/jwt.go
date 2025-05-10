package util

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWTForDid(did string) (string, error) {
	var secret = []byte(GetConfig("SECRET"))

	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	//claims["exp"] = time.Now().Add(10 * time.Minute)
	claims["authorized"] = true
	claims["user"] = did

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

type AuthClaims struct {
	Authorized bool   `json:"authorized"`
	UserDid    string `json:"user"`
	jwt.RegisteredClaims
}

func ParseJWT(tokenString string) (*AuthClaims, error) {
	// Parse the token
	token, err := jwt.ParseWithClaims(tokenString, &AuthClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Replace this with your actual secret key
		return []byte(GetConfig("SECRET")), nil
	})

	if err != nil {
		return nil, fmt.Errorf("error parsing token: %v", err)
	}

	// Type assert the claims
	if claims, ok := token.Claims.(*AuthClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}
