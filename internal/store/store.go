package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/philipboen/tokenless-csrf-api/internal/store/sessions"
	"github.com/philipboen/tokenless-csrf-api/internal/store/users"
)

// DBStore is the interface that all services will use.
type DBStore interface {
	Users() users.Querier
	Sessions() sessions.Querier
	WithTx(ctx context.Context, fn func(tx DBStore) error) error
}

type Store struct {
	db       *pgxpool.Pool
	users    users.Querier
	sessions sessions.Querier
}

// Guarantee Store satisfies DBStore at compile time
var _ DBStore = (*Store)(nil)

func NewStore(pool *pgxpool.Pool) DBStore {
	return &Store{
		db:       pool,
		users:    users.New(pool),
		sessions: sessions.New(pool),
	}
}

// Getters for the query interfaces
func (s *Store) Users() users.Querier       { return s.users }
func (s *Store) Sessions() sessions.Querier { return s.sessions }

// WithTx executes the provided function within a database transaction. If the function returns an error, the transaction is rolled back. If it succeeds, the transaction is committed.
func (s *Store) WithTx(ctx context.Context, fn func(tx DBStore) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Re-initialize queries but bind them to the transaction (tx)
	txStore := &Store{
		users:    users.New(tx),
		sessions: sessions.New(tx),
	}

	if err := fn(txStore); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
