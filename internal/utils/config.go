package utils

import (
	"errors"
	"time"
)

var (
	QueryTimeoutDuration = time.Second * 5
	ErrDuplicateEmail    = errors.New("email already in use")
)
