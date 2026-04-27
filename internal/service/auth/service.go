package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/sandoxlabs99/api/internal/security/password"
	"github.com/sandoxlabs99/api/internal/store/users"
	"github.com/sandoxlabs99/api/internal/utils"
)

type Service struct {
	users UserStore
}

func NewService(userStore UserStore) *Service {
	return &Service{
		users: userStore,
	}
}

type RegisterParam struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

func (s *Service) RegisterUser(ctx context.Context, payload RegisterParam) (users.CreateUserRow, error) {
	_, err := s.users.GetUserByEmail(ctx, payload.Email)
	if err == nil {
		return users.CreateUserRow{}, utils.ErrDuplicateEmail
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return users.CreateUserRow{}, err
	}

	passwordHash, err := password.Hash(payload.Password)
	if err != nil {
		return users.CreateUserRow{}, err
	}

	publicID, err := gonanoid.New()
	if err != nil {
		return users.CreateUserRow{}, err
	}

	var params = users.CreateUserParams{
		PublicID:  publicID,
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  passwordHash,
	}

	dbUser, err := s.users.CreateUser(ctx, params)
	if err != nil {
		return users.CreateUserRow{}, err
	}

	return dbUser, err
}
