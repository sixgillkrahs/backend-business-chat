package repository

import (
	"context"

	"github.com/sixgillkrahs/backend-business-chat/internal/domain"
	"github.com/sixgillkrahs/backend-business-chat/internal/infrastructure/database"
)

type settingRepository struct {
	baseRepository[domain.Setting]
}

func NewSettingRepository(db *database.PostgresDB) domain.SettingRepository {
	return &settingRepository{
		baseRepository: newBaseRepository[domain.Setting](db),
	}
}

func (s *settingRepository) GetSettingPaging(ctx context.Context) error {
	return nil
}

func (s *settingRepository) Create(ctx context.Context, setting *domain.Setting) error {

	return nil
}
