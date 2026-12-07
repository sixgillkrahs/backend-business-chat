package application

import (
	"context"

	"github.com/sixgillkrahs/backend-business-chat/internal/config"
	"github.com/sixgillkrahs/backend-business-chat/internal/domain"
)

type SettingService struct {
	config      *config.Config
	settingRepo domain.SettingRepository
}

func NewSettingService(
	cfg *config.Config,
	settingRepo domain.SettingRepository,
) *SettingService {
	return &SettingService{
		config:      cfg,
		settingRepo: settingRepo,
	}
}

func (s *SettingService) GetConfig() *config.Config {
	return s.config
}

func (s *SettingService) GetSettingPaging(ctx context.Context) {

}
