package handlers

import (
	"net/http"
	"strings"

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

func (h *SettingHandler) CreateSetting(c *gin.Context) {
	key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if key == "" {
		utils.Error(c, http.StatusBadRequest, "Thiếu header Idempotency-Key")
		return
	}
	if len(key) > 128 {
		utils.Error(c, http.StatusBadRequest, "Idempotency-Key quá dài")
		return
	}
	utils.Success(c, gin.H{"message": "ôke"})
}
