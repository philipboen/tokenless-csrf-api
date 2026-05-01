package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandoxlabs99/api/internal/store/users"
)

type Store struct {
	Users *users.Queries
	db    *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		Users: users.New(pool),
		db:    pool,
	}
}

func (s *Store) WithTx(ctx context.Context, fn func(txStore *Store) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	txStore := &Store{
		Users: s.Users.WithTx(tx),
	}

	if err := fn(txStore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
