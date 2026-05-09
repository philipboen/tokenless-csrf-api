package session

import (
	"context"
	"time"

	"github.com/sandoxlabs99/api/internal/auth"
	"github.com/sandoxlabs99/api/internal/store"
	"github.com/sandoxlabs99/api/internal/utils"
)

type Service struct {
	store store.DBStore
}

func NewService(
	store store.DBStore,
) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) ValidateSession(ctx context.Context, token string) (userId int64, err error) {
	tokenHash, err := auth.DecodeSessionToken(token)
	if err != nil {
		return 0, err
	}

	session, err := s.store.Sessions().GetSessionByToken(ctx, tokenHash)
	if err != nil {
		return 0, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		if err := s.store.Sessions().DeleteSessionByID(ctx, session.ID); err != nil {
			return 0, err
		}
		return 0, utils.ErrSessionExpired
	}

	return session.UserID, nil
}

func (s *Service) InvalidateSession(ctx context.Context, token string) error {
	tokenHash, err := auth.DecodeSessionToken(token)
	if err != nil {
		return err
	}

	return s.store.Sessions().DeleteSessionByToken(ctx, tokenHash)
}
