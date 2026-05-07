package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

type Token struct {
	Selector      string
	VerifierHash  []byte
	URLReadyToken string
}

type SessionToken struct {
	Token     string
	TokenHash []byte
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

func DecodeToken(encoded string) (selector string, verifierHash []byte, err error) {
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", nil, err
	}

	parts := strings.Split(string(raw), ":")
	if len(parts) != 2 {
		return "", nil, errors.New("invalid token format")
	}

	verifierBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", nil, err
	}

	hash := sha256.Sum256(verifierBytes)

	return parts[0], hash[:], nil
}

func GenerateSessionToken() (*SessionToken, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256(b)

	return &SessionToken{
		Token:     token,
		TokenHash: hash[:],
	}, nil
}

func DecodeSessionToken(token string) (tokenHash []byte, err error) {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(b)

	return hash[:], nil
}
