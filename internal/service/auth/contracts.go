package auth

import (
	"context"

	"github.com/sandoxlabs99/api/internal/store/users"
)

type UserStore interface {
	GetUserIDByEmail(ctx context.Context, email string) (int64, error)
	CreateUser(ctx context.Context, args users.CreateUserParams) (users.CreateUserRow, error)
	GetUserIDAndPasswordByEmail(ctx context.Context, email string) (users.GetUserIDAndPasswordByEmailRow, error)
}
