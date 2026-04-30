package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/sandoxlabs99/api/internal/auth"
	"github.com/sandoxlabs99/api/internal/auth/hasher"
	"github.com/sandoxlabs99/api/internal/mailer"
	"github.com/sandoxlabs99/api/internal/store/users"
	"github.com/sandoxlabs99/api/internal/utils"
)

type Service struct {
	users           UserStore
	db              *pgxpool.Pool
	hasher          hasher.Client
	mailer          mailer.Client
	verificationExp time.Duration
	appName,
	address string
}

func NewService(userStore UserStore, db *pgxpool.Pool, hasher hasher.Client, mailer mailer.Client, verificationExp time.Duration, appName, address string) *Service {
	return &Service{
		users:           userStore,
		db:              db,
		hasher:          hasher,
		mailer:          mailer,
		verificationExp: verificationExp,
		appName:         appName,
		address:         address,
	}
}

type RegisterParam struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

type RegisterArgs struct {
	UserDBID   int64
	PublicID   string
	LastName   string
	VerifiedAt *time.Time
}

func (s *Service) RegisterUser(ctx context.Context, payload RegisterParam) (*RegisterArgs, error) {
	var (
		dbUser    users.CreateUserRow
		tokenData *auth.Token
	)

	_, err := s.users.GetUserIDByEmail(ctx, payload.Email)
	if err == nil {
		return nil, utils.ErrDuplicateEmail
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	err = s.withTx(ctx, func(q *users.Queries) error {
		passwordHash, err := s.hasher.Hash(payload.Password)
		if err != nil {
			return err
		}

		publicID, err := gonanoid.New()
		if err != nil {
			return err
		}

		dbUser, err = q.CreateUser(ctx, users.CreateUserParams{
			PublicID:  publicID,
			FirstName: payload.FirstName,
			LastName:  payload.LastName,
			Email:     payload.Email,
			Password:  passwordHash,
		})
		if err != nil {
			if utils.IsUniqueViolation(err) {
				return utils.ErrDuplicateEmail
			}
			return err
		}

		tokenData, err = auth.GenerateToken()
		if err != nil {
			return err
		}

		if err := q.CreateVerification(ctx, users.CreateVerificationParams{
			UserID:     dbUser.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "email_verification",
			ExpiresAt:  time.Now().Add(s.verificationExp),
		}); err != nil {
			return err
		}

		return nil
	})

	verificationURL := fmt.Sprintf("%s/auth/verify?token=%s", s.address, tokenData.URLReadyToken)

	verificationData := mailer.EmailVerificationData{
		UserName:        payload.FirstName,
		VerificationURL: verificationURL,
	}

	if err := s.mailer.SendEmailVerification(payload.Email, verificationData); err != nil {
		if err := s.users.DeleteUserByID(ctx, dbUser.ID); err != nil {
			return nil, err
		}

		return nil, err
	}

	return &RegisterArgs{
		UserDBID: dbUser.ID,
		PublicID: dbUser.PublicID,
		LastName: dbUser.LastName,
	}, err
}

type SigninParam struct {
	Email    string
	Password string
}

func (s *Service) SigninUser(ctx context.Context, payload SigninParam) error {
	dbUser, err := s.users.GetUserIDAndPasswordByEmail(ctx, payload.Email)
	if err != nil {
		return err
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return utils.ErrInvalidCredentials
	}

	passwordMatch, err := s.hasher.Validate(payload.Password, dbUser.Password)
	if err != nil {
		return err
	}

	if !passwordMatch {
		return utils.ErrInvalidCredentials
	}

	return nil
}

func (s *Service) withTx(ctx context.Context, fn func(q *users.Queries) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := s.users.WithTx(tx)

	if err := fn(q); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
