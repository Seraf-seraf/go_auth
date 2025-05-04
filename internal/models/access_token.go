package models

import (
	"github.com/golang-jwt/jwt/v5"
	"strconv"
)

type AccessToken struct {
	Jwt *jwt.Token
}

func (t *AccessToken) GetUserID() (uint, error) {
	subject, err := t.Jwt.Claims.GetSubject()
	if err != nil {
		return 0, err
	}

	u64, err := strconv.ParseUint(subject, 10, 32)
	if err != nil {
		return 0, err
	}

	id := uint(u64)

	return id, nil
}
