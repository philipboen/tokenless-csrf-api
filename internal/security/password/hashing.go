package password

import (
	"crypto/rand"

	"golang.org/x/crypto/scrypt"
)

func Hash(password string) ([]byte, error) {
	N := 32768
	r := 8
	p := 1
	keyLen := 32
	saltLen := 16

	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return []byte{}, err
	}

	return scrypt.Key([]byte(password), salt, N, r, p, keyLen)
}
