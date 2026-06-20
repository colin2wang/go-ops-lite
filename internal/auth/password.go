package auth

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	passwordLength = 16
	charset        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
)

func GenerateRandomPassword() (string, error) {
	密码 := make([]byte, passwordLength)
	for i := range 密码 {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("failed to generate random password: %w", err)
		}
		密码[i] = charset[n.Int64()]
	}
	return string(密码), nil
}
