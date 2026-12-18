package config

import (
	"context"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

type contextKey struct{}

// NewContext returns a copy of ctx that carries cfg.
//
// The CLI uses it to hand the loaded configuration to its commands.
func NewContext(ctx context.Context, cfg *model.Config) context.Context {
	return context.WithValue(ctx, contextKey{}, cfg)
}

// FromContext returns the configuration stored in ctx, or an empty one if ctx has none.
func FromContext(ctx context.Context) *model.Config {
	if ctx != nil {
		if cfg, ok := ctx.Value(contextKey{}).(*model.Config); ok && cfg != nil {
			return cfg
		}
	}
	return &model.Config{}
}
