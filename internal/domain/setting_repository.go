package domain

import (
	"context"
)

type SettingRepository interface {
	GetSettingPaging(ctx context.Context) error
	Create(ctx context.Context, setting *Setting) error
}
