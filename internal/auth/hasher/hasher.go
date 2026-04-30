package hasher

type Client interface {
	Hash(password string) ([]byte, error)
	Validate(plaintext string, hashedPassword []byte) (bool, error)
}
