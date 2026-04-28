package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"

	"golang.org/x/crypto/scrypt"
)

var N, r, p, keyLen, saltLen = 32768, 8, 1, 32, 16

func Hash(password string) ([]byte, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	key, err := scrypt.Key([]byte(password), salt, N, r, p, keyLen)
	if err != nil {
		return nil, err
	}

	return append(salt, key...), nil
}

func Validate(plaintext string, hashedPassword []byte) (bool, error) {
	if len(hashedPassword) != saltLen+keyLen {
		return false, errors.New("invalid hash length")
	}

	salt := hashedPassword[:16]
	storedKey := hashedPassword[16:]
	computedKey, err := scrypt.Key([]byte(plaintext), salt, N, r, p, keyLen)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(storedKey, computedKey) == 1, nil
}
