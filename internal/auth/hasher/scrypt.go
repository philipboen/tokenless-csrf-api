package hasher

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"

	"golang.org/x/crypto/scrypt"
)

type ScryptHasher struct {
	N,
	R,
	P,
	KeyLen,
	SaltLen int
}

func NewScryptHasher(N, r, p, keyLen, saltLen int) (*ScryptHasher, error) {
	switch {
	case N <= 0:
		return nil, errors.New("n parameter must be positive")
	case r <= 0:
		return nil, errors.New("r parameter must be positive")
	case p <= 0:
		return nil, errors.New("p parameter must be positive")
	case keyLen <= 0:
		return nil, errors.New("keylen parameter must be positive")
	case saltLen <= 0:
		return nil, errors.New("saltlen parameter must be positive")
	}

	return &ScryptHasher{
		N:       N,
		R:       r,
		P:       p,
		KeyLen:  keyLen,
		SaltLen: saltLen,
	}, nil
}

func (s *ScryptHasher) Hash(password string) ([]byte, error) {
	salt := make([]byte, s.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	key, err := scrypt.Key([]byte(password), salt, s.N, s.R, s.P, s.KeyLen)
	if err != nil {
		return nil, err
	}

	return append(salt, key...), nil
}

func (s *ScryptHasher) Validate(plaintext string, hashedPassword []byte) (bool, error) {
	if len(hashedPassword) != s.SaltLen+s.KeyLen {
		return false, errors.New("invalid hash length")
	}

	salt := hashedPassword[:s.SaltLen]
	storedKey := hashedPassword[s.SaltLen:]
	computedKey, err := scrypt.Key([]byte(plaintext), salt, s.N, s.R, s.P, s.KeyLen)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(storedKey, computedKey) == 1, nil
}
