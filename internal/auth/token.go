package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type Token struct {
	Selector      string
	VerifierHash  []byte
	URLReadyToken string
}

func GenerateToken() (*Token, error) {
	selector, err := gonanoid.New()
	if err != nil {
		return nil, err
	}

	verifier := make([]byte, 32)
	if _, err := rand.Read(verifier); err != nil {
		return nil, err
	}

	hash := sha256.Sum256(verifier)

	payload := selector + ":" + base64.RawURLEncoding.EncodeToString(verifier)

	UrlReadyToken := base64.RawURLEncoding.EncodeToString([]byte(payload))

	return &Token{
		Selector:      selector,
		VerifierHash:  hash[:],
		URLReadyToken: UrlReadyToken,
	}, nil
}
