package user

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

const (
	issuer = "jieyuc"
	expire = 24 * 60 * 60
	secret = "jiyuc-ai-coder-xSFaewqfasaH"
)

type Claims struct {
	ID       int64
	Username string
	jwt.StandardClaims
}

func GenerateToken(user *User) string {
	claim := &Claims{
		ID:       user.Id,
		Username: user.Username,
		StandardClaims: jwt.StandardClaims{
			Issuer:    issuer,
			ExpiresAt: time.Now().Add(time.Second * expire).Unix(),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claim).SignedString([]byte(secret))
	if err != nil {
		panic(err)
	}
	return token
}

func VerifyToken(token string) (*Claims, error) {
	claim := &Claims{}
	if _, err := jwt.ParseWithClaims(token, claim, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}); err != nil {
		return nil, err
	}
	return claim, nil
}
