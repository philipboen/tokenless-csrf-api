package auth

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sandoxlabs99/api/internal/store/users"
)

type UserStore interface {
	GetUserIDByEmail(ctx context.Context, email string) (int64, error)
	CreateUser(ctx context.Context, args users.CreateUserParams) (users.CreateUserRow, error)
	GetUserIDAndPasswordByEmail(ctx context.Context, email string) (users.GetUserIDAndPasswordByEmailRow, error)
	DeleteUserByID(ctx context.Context, id int64) error
	CreateVerification(ctx context.Context, arg users.CreateVerificationParams) error
	WithTx(tx pgx.Tx) *users.Queries
}
