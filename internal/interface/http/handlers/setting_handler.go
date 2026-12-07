package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/sixgillkrahs/backend-business-chat/internal/application"
	"github.com/sixgillkrahs/backend-business-chat/pkg/utils"
)

type SettingHandler struct {
	SettingService *application.SettingService
}

func NewSettingHandler(settingService *application.SettingService) SettingHandler {
	return SettingHandler{SettingService: settingService}
}

func (h *SettingHandler) GetSetting(c *gin.Context) {
	utils.Success(c, gin.H{"message": "ôke"})
}
