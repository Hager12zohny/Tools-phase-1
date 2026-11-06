package platform

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64
	Role   string
}

const TokenTTL = 24 * time.Hour

func SignToken(secret string, c Claims) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  strconv.FormatInt(c.UserID, 10),
		"role": c.Role,
		"exp":  time.Now().Add(TokenTTL).Unix(),
	})
	return t.SignedString([]byte(secret))
}

func VerifyToken(secret, raw string) (Claims, error) {
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !tok.Valid {
		return Claims{}, errors.New("invalid token")
	}
	mc, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, errors.New("invalid claims")
	}
	sub, _ := mc["sub"].(string)
	role, _ := mc["role"].(string)
	id, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || role == "" {
		return Claims{}, errors.New("invalid claims")
	}
	return Claims{UserID: id, Role: role}, nil
}
