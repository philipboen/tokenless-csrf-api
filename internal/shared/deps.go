package shared

import (
	"github.com/go-playground/validator/v10"
	"github.com/sandoxlabs99/api/internal/store"
	"go.uber.org/zap"
)

type Dependencies struct {
	Logger   *zap.SugaredLogger
	Store    *store.Store
	Validate *validator.Validate
}
