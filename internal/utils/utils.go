package utils

import (
	"errors"
	"unicode"

	"github.com/jackc/pgx/v5/pgconn"
)

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func IsSecurePassword(pass string) bool {
	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, c := range pass {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasNumber = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c) || c == ' ' || c > unicode.MaxASCII:
			// Treat punctuation, symbol, spaces, or non-ascii as special
			hasSpecial = true
		default:
			// Any remaining non-letter, non-number ascii characters
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasNumber && hasSpecial
}
