package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/sandoxlabs99/api/internal/auth"
	"github.com/sandoxlabs99/api/internal/auth/hasher"
	"github.com/sandoxlabs99/api/internal/mailer"
	"github.com/sandoxlabs99/api/internal/store"
	"github.com/sandoxlabs99/api/internal/store/users"
	"github.com/sandoxlabs99/api/internal/utils"
)

type Service struct {
	store           *store.Store
	db              *pgxpool.Pool
	hasher          hasher.Client
	mailer          mailer.Client
	mailWorker      *mailer.Worker
	verificationExp time.Duration
	appName,
	address string
}

type Config struct {
	VerificationExp time.Duration
	AppName         string
	Address         string
}

func NewService(
	store *store.Store,
	db *pgxpool.Pool,
	hasher hasher.Client,
	mailer mailer.Client,
	mailWorker *mailer.Worker,
	cfg Config,
) *Service {
	return &Service{
		store:           store,
		db:              db,
		hasher:          hasher,
		mailer:          mailer,
		mailWorker:      mailWorker,
		verificationExp: cfg.VerificationExp,
		appName:         cfg.AppName,
		address:         cfg.Address,
	}
}

type RegisterParam struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

type RegisterArgs struct {
	UserDBID int64
	PublicID string
	LastName string
}

func (s *Service) RegisterUser(ctx context.Context, payload RegisterParam) (*RegisterArgs, error) {
	reqID := middleware.GetReqID(ctx)

	// Fail fast on email already exists before touching the transaction.
	// The unique constraint inside the transaction handles the rare concurrent case.
	_, err := s.store.Users.GetUserByEmail(ctx, payload.Email)
	if err == nil {
		return nil, utils.ErrDuplicateEmail
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var (
		dbUser    users.CreateUserRow
		tokenData *auth.Token
	)

	if err = s.store.WithTx(ctx, func(txStore *store.Store) error {
		passwordHash, err := s.hasher.Hash(payload.Password)
		if err != nil {
			return err
		}

		publicID, err := gonanoid.New()
		if err != nil {
			return err
		}

		dbUser, err = txStore.Users.CreateUser(ctx, users.CreateUserParams{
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

		return txStore.Users.CreateVerification(ctx, users.CreateVerificationParams{
			UserID:     dbUser.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "email_verification",
			ExpiresAt:  time.Now().Add(s.verificationExp),
		})
	}); err != nil {
		return nil, err
	}

	// After transaction committed successfully.
	verificationURL := fmt.Sprintf("%s?token=%s", s.address, tokenData.URLReadyToken)

	verificationData := mailer.EmailVerificationData{
		UserName:        payload.FirstName,
		VerificationURL: verificationURL,
	}

	s.mailWorker.Enqueue(mailer.Job{
		To:    payload.Email,
		ReqID: reqID,
		Send: func(ctx context.Context, m mailer.Client) error {
			return m.SendEmailVerification(ctx, payload.Email, verificationData)
		},
	})

	return &RegisterArgs{
		UserDBID: dbUser.ID,
		PublicID: dbUser.PublicID,
		LastName: dbUser.LastName,
	}, nil
}

type SigninParam struct {
	Email    string
	Password string
}

func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	selector, verifier, err := auth.DecodeToken(token)
	if err != nil {
		return utils.ErrInvalidToken
	}

	record, err := s.store.Users.GetVerificationByIdentifier(ctx, selector)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return utils.ErrInvalidToken
		}
		return err
	}

	// check expiry
	if time.Now().After(record.ExpiresAt) {
		return utils.ErrTokenExpired
	}

	// verify hash
	hash := sha256.Sum256(verifier)
	if subtle.ConstantTimeCompare(hash[:], record.Value) != 1 {
		return utils.ErrInvalidToken
	}

	// mark user verified + delete token
	return s.store.WithTx(ctx, func(txStore *store.Store) error {
		if err := txStore.Users.MarkUserVerified(ctx, record.UserID); err != nil {
			return err
		}

		return txStore.Users.DeleteVerificationByUserID(ctx, record.UserID)
	})
}

func (s *Service) SigninUser(ctx context.Context, payload SigninParam) error {
	dbUser, err := s.store.Users.GetUserAndPasswordByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return utils.ErrInvalidCredentials
		}
		return err
	}

	match, err := s.hasher.Validate(payload.Password, dbUser.Password)
	if err != nil {
		return err
	}
	if !match {
		return utils.ErrInvalidCredentials
	}

	if !dbUser.VerifiedAt.Valid {
		return utils.ErrEmailNotVerified
	}

	return nil
}

func (s *Service) ResendVerification(ctx context.Context, email string) error {
	reqID := middleware.GetReqID(ctx)
	user, err := s.store.Users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	if user.VerifiedAt.Valid {
		return nil
	}

	var tokenData *auth.Token

	err = s.store.WithTx(ctx, func(txStore *store.Store) error {
		// optional: clean old tokens
		if err := txStore.Users.DeleteVerificationByUserID(ctx, user.ID); err != nil {
			return err
		}

		tokenData, err = auth.GenerateToken()
		if err != nil {
			return err
		}

		return txStore.Users.CreateVerification(ctx, users.CreateVerificationParams{
			UserID:     user.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "email_verification",
			ExpiresAt:  time.Now().Add(s.verificationExp),
		})
	})
	if err != nil {
		return err
	}

	s.mailWorker.Enqueue(mailer.Job{
		To:    email,
		ReqID: reqID,
		Send: func(ctx context.Context, m mailer.Client) error {
			return m.SendEmailVerification(ctx, email, mailer.EmailVerificationData{
				UserName:        user.FirstName,
				VerificationURL: fmt.Sprintf("%s/auth/verify-email/activate?token=%s", s.address, tokenData.URLReadyToken),
			})
		},
	})

	return nil
}
