package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/philipboen/tokenless-csrf-api/internal/auth"
	"github.com/philipboen/tokenless-csrf-api/internal/auth/hasher"
	"github.com/philipboen/tokenless-csrf-api/internal/mailer"
	"github.com/philipboen/tokenless-csrf-api/internal/store"
	"github.com/philipboen/tokenless-csrf-api/internal/store/sessions"
	"github.com/philipboen/tokenless-csrf-api/internal/store/users"
	"github.com/philipboen/tokenless-csrf-api/internal/utils"
)

type MailWorker interface {
	Enqueue(job mailer.Job)
}

type Service struct {
	store      store.DBStore
	hasher     hasher.Client
	mailer     mailer.Client
	mailWorker MailWorker
	cfg        Config
}

type Config struct {
	VerificationURL,
	VerificationExpFormatted,
	ResetPasswordURL,
	ResetPasswordExpFormatted string
	VerificationExp,
	ResetPasswordExp time.Duration
}

func NewService(
	store store.DBStore,
	hasher hasher.Client,
	mailer mailer.Client,
	mailWorker MailWorker,
	cfg Config,
) *Service {
	return &Service{
		store:      store,
		hasher:     hasher,
		mailer:     mailer,
		mailWorker: mailWorker,
		cfg:        cfg,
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
	_, err := s.store.Users().GetUserByEmail(ctx, payload.Email)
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

	if err = s.store.WithTx(ctx, func(txStore store.DBStore) error {
		passwordHash, err := s.hasher.Hash(payload.Password)
		if err != nil {
			return err
		}

		publicID, err := gonanoid.New()
		if err != nil {
			return err
		}

		dbUser, err = txStore.Users().CreateUser(ctx, users.CreateUserParams{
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

		return txStore.Users().CreateUserToken(ctx, users.CreateUserTokenParams{
			UserID:     dbUser.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "email_verification",
			ExpiresAt:  time.Now().Add(s.cfg.VerificationExp),
		})
	}); err != nil {
		return nil, err
	}

	// After transaction committed successfully.
	verificationURL := fmt.Sprintf("%s/%s", s.cfg.VerificationURL, tokenData.URLReadyToken)

	verificationData := mailer.EmailTemplateData{
		UserName:  payload.FirstName,
		URL:       verificationURL,
		ExpiresAt: s.cfg.VerificationExpFormatted,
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

type VerifyEmailParam struct {
	Token,
	IpAddress,
	UserAgent string
}

func (s *Service) VerifyEmail(ctx context.Context, payload VerifyEmailParam) (*SessionToken, error) {
	selector, verifierHash, err := auth.DecodeToken(payload.Token)
	if err != nil {
		return nil, utils.ErrInvalidToken
	}

	record, err := s.store.Users().GetUserTokenByIdentifier(ctx, selector)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, utils.ErrInvalidToken
		}
		return nil, err
	}

	// check expiry
	if time.Now().After(record.ExpiresAt) {
		return nil, utils.ErrTokenExpired
	}

	// verify hash
	if subtle.ConstantTimeCompare(verifierHash, record.Value) != 1 {
		return nil, utils.ErrInvalidToken
	}

	// mark user verified and delete token
	if err := s.store.WithTx(ctx, func(txStore store.DBStore) error {
		if err := txStore.Users().MarkUserVerified(ctx, record.UserID); err != nil {
			return err
		}

		return txStore.Users().DeleteUserTokenByUserIDAndType(ctx, users.DeleteUserTokenByUserIDAndTypeParams{
			UserID: record.UserID,
			Type:   "email_verification",
		})
	}); err != nil {
		return nil, err
	}

	sessionToken, err := auth.GenerateSessionToken()
	if err != nil {
		return nil, err
	}

	if err := s.store.Sessions().CreateSession(ctx, sessions.CreateSessionParams{
		UserID:    record.UserID,
		Token:     sessionToken.TokenHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IpAddress: pgtype.Text{
			String: payload.IpAddress,
			Valid:  true,
		},
		UserAgent: pgtype.Text{
			String: payload.UserAgent,
			Valid:  true,
		},
	}); err != nil {
		return nil, err
	}

	return &SessionToken{
		Token:     sessionToken.Token,
		TokenHash: sessionToken.TokenHash,
	}, nil
}

type SigninParam struct {
	Email,
	Password,
	IPAddress,
	UserAgent string
}

type SessionToken struct {
	Token     string
	TokenHash []byte
}

func (s *Service) SigninUser(ctx context.Context, payload SigninParam) (*SessionToken, error) {
	dbUser, err := s.store.Users().GetUserAndPasswordByEmail(ctx, payload.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, utils.ErrInvalidCredentials
		}
		return nil, err
	}

	match, err := s.hasher.Validate(payload.Password, dbUser.Password)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, utils.ErrInvalidCredentials
	}

	if !dbUser.VerifiedAt.Valid {
		return nil, utils.ErrEmailNotVerified
	}

	sessionToken, err := auth.GenerateSessionToken()
	if err != nil {
		return nil, err
	}

	if err := s.store.Sessions().CreateSession(ctx, sessions.CreateSessionParams{
		UserID:    dbUser.ID,
		Token:     sessionToken.TokenHash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IpAddress: pgtype.Text{
			String: payload.IPAddress,
			Valid:  true,
		},
		UserAgent: pgtype.Text{
			String: payload.UserAgent,
			Valid:  true,
		},
	}); err != nil {
		return nil, err
	}

	return &SessionToken{
		Token:     sessionToken.Token,
		TokenHash: sessionToken.TokenHash,
	}, nil
}

func (s *Service) ResendVerification(ctx context.Context, email string) error {
	reqID := middleware.GetReqID(ctx)
	user, err := s.store.Users().GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	count, err := s.store.Users().CountUserTokensByUserIDAndType(ctx, users.CountUserTokensByUserIDAndTypeParams{
		UserID: user.ID,
		Type:   "email_verification",
	})
	if err != nil {
		return err
	}

	if count >= 5 {
		return nil
	}

	existingVerification, err := s.store.Users().GetUserTokenByUserIDAndType(ctx, users.GetUserTokenByUserIDAndTypeParams{
		UserID: user.ID,
		Type:   "email_verification",
	})
	if err == nil {
		if time.Now().Before(existingVerification.ExpiresAt) {
			return nil
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	var tokenData *auth.Token

	err = s.store.WithTx(ctx, func(txStore store.DBStore) error {
		tokenData, err = auth.GenerateToken()
		if err != nil {
			return err
		}

		return txStore.Users().CreateUserToken(ctx, users.CreateUserTokenParams{
			UserID:     user.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "email_verification",
			ExpiresAt:  time.Now().Add(s.cfg.VerificationExp),
		})
	})
	if err != nil {
		return err
	}

	verificationURL := fmt.Sprintf("%s/%s", s.cfg.VerificationURL, tokenData.URLReadyToken)

	verificationData := mailer.EmailTemplateData{
		UserName:  user.FirstName,
		URL:       verificationURL,
		ExpiresAt: s.cfg.VerificationExpFormatted,
	}

	s.mailWorker.Enqueue(mailer.Job{
		To:    email,
		ReqID: reqID,
		Send: func(ctx context.Context, m mailer.Client) error {
			return m.SendEmailVerification(ctx, email, verificationData)
		},
	})

	return nil
}

type GetCurrentUserArgs struct {
	PublicID   string
	FirstName  string
	LastName   string
	Email      string
	VerifiedAt pgtype.Timestamptz
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (s *Service) GetCurrentUser(ctx context.Context, userId int64) (*GetCurrentUserArgs, error) {
	user, err := s.store.Users().GetUserByInternalID(ctx, userId)
	if err != nil {
		return nil, err
	}

	return &GetCurrentUserArgs{
		PublicID:   user.PublicID,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Email:      user.Email,
		VerifiedAt: user.VerifiedAt,
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}, nil
}

func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	reqID := middleware.GetReqID(ctx)
	user, err := s.store.Users().GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	var tokenData *auth.Token

	err = s.store.WithTx(ctx, func(txStore store.DBStore) error {
		if err := txStore.Users().DeleteUserTokenByUserIDAndType(ctx, users.DeleteUserTokenByUserIDAndTypeParams{
			UserID: user.ID,
			Type:   "password_reset",
		}); err != nil {
			return err
		}

		tokenData, err = auth.GenerateToken()
		if err != nil {
			return err
		}

		return txStore.Users().CreateUserToken(ctx, users.CreateUserTokenParams{
			UserID:     user.ID,
			Identifier: tokenData.Selector,
			Value:      tokenData.VerifierHash,
			Type:       "password_reset",
			ExpiresAt:  time.Now().Add(s.cfg.ResetPasswordExp),
		})
	})
	if err != nil {
		return err
	}

	resetPasswordURL := fmt.Sprintf("%s/%s", s.cfg.ResetPasswordURL, tokenData.URLReadyToken)

	resetPasswordData := mailer.EmailTemplateData{
		UserName:  user.FirstName,
		URL:       resetPasswordURL,
		ExpiresAt: s.cfg.ResetPasswordExpFormatted,
	}

	s.mailWorker.Enqueue(mailer.Job{
		To:    email,
		ReqID: reqID,
		Send: func(ctx context.Context, m mailer.Client) error {
			return m.SendResetPassword(ctx, email, resetPasswordData)
		},
	})

	return nil
}

func (s *Service) VerifyResetPasswordToken(ctx context.Context, token string) error {
	selector, verifierHash, err := auth.DecodeToken(token)
	if err != nil {
		return utils.ErrInvalidToken
	}

	record, err := s.store.Users().GetUserTokenByIdentifier(ctx, selector)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return utils.ErrInvalidToken
		case record.Type != "password_reset":
			return utils.ErrInvalidToken
		}

		return err
	}

	if time.Now().After(record.ExpiresAt) {
		return utils.ErrTokenExpired
	}

	if subtle.ConstantTimeCompare(verifierHash, record.Value) != 1 {
		return utils.ErrInvalidToken
	}

	return nil
}

func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	selector, verifierHash, err := auth.DecodeToken(token)
	if err != nil {
		return utils.ErrInvalidToken
	}

	record, err := s.store.Users().GetUserTokenByIdentifier(ctx, selector)
	if err != nil || record.Type != "password_reset" {
		return utils.ErrInvalidToken
	}

	if time.Now().After(record.ExpiresAt) {
		return utils.ErrTokenExpired
	}

	if subtle.ConstantTimeCompare(verifierHash, record.Value) != 1 {
		return utils.ErrInvalidToken
	}

	passwordHash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}

	user, err := s.store.Users().GetUserByInternalID(ctx, record.UserID)
	if err != nil {
		return err
	}

	return s.store.WithTx(ctx, func(txStore store.DBStore) error {
		if err := txStore.Users().UpdateUserPassword(ctx, users.UpdateUserPasswordParams{
			Password: passwordHash,
			ID:       record.UserID,
		}); err != nil {
			return err
		}

		if err := txStore.Users().DeleteUserTokenByUserIDAndType(ctx, users.DeleteUserTokenByUserIDAndTypeParams{
			UserID: record.UserID,
			Type:   "password_reset",
		}); err != nil {
			return err
		}

		if !user.VerifiedAt.Valid {
			if err := txStore.Users().MarkUserVerified(ctx, record.UserID); err != nil {
				return err
			}

			if err := txStore.Users().DeleteUserTokenByUserIDAndType(ctx, users.DeleteUserTokenByUserIDAndTypeParams{
				UserID: record.UserID,
				Type:   "email_verification",
			}); err != nil {
				return err
			}
		}

		return nil
	})
}
