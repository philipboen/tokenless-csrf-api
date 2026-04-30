package auth

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sandoxlabs99/api/internal/store/users"
)

type UserStore interface {
	CreateUser(ctx context.Context, arg users.CreateUserParams) (users.CreateUserRow, error)
	CreateVerification(ctx context.Context, arg users.CreateVerificationParams) error
	DeleteUserByID(ctx context.Context, id int64) error
	DeleteVerificationByUserID(ctx context.Context, userID int64) error
	GetUser(ctx context.Context, publicID string) (users.GetUserRow, error)
	GetUserAndPasswordByEmail(ctx context.Context, email string) (users.User, error)
	GetUserByEmail(ctx context.Context, email string) (users.GetUserByEmailRow, error)
	GetVerificationByIdentifier(ctx context.Context, identifier string) (users.Verification, error)
	MarkUserVerified(ctx context.Context, id int64) error
	WithTx(tx pgx.Tx) *users.Queries
}
