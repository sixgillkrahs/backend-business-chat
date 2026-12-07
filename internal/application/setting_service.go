package application

import (
	"github.com/sixgillkrahs/backend-business-chat/internal/config"
)

type SettingService struct {
	config *config.Config
}

func NewSettingService(
	cfg *config.Config,
) *SettingService {
	return &SettingService{
		config: cfg,
	}
}

func (s *SettingService) GetConfig() *config.Config {
	return s.config
}

// func (s *AuthService) SetOAuthRepo(repo domain.OAuthRepository) {
// 	s.oauthRepo = repo
// }
