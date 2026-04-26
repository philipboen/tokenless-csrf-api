package store

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sandoxlabs99/api/internal/store/users"
)

type Store struct {
	Users *users.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		Users: users.New(pool),
	}
}
