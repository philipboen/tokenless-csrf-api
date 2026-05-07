package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandoxlabs99/api/internal/store/sessions"
	"github.com/sandoxlabs99/api/internal/store/users"
)

type Store struct {
	db       *pgxpool.Pool
	Users    *users.Queries
	Sessions *sessions.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		db:       pool,
		Users:    users.New(pool),
		Sessions: sessions.New(pool),
	}
}

func (s *Store) WithTx(ctx context.Context, fn func(txStore *Store) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	txStore := &Store{
		Users:    s.Users.WithTx(tx),
		Sessions: s.Sessions.WithTx(tx),
	}

	if err := fn(txStore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
