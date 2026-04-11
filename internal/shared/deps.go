package shared

import "go.uber.org/zap"

type Dependencies struct {
	Logger *zap.SugaredLogger
}
