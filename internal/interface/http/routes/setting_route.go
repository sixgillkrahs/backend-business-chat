package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sixgillkrahs/backend-business-chat/internal/interface/http/handlers"
	"github.com/sixgillkrahs/backend-business-chat/internal/interface/http/middleware"
)

func SettingRoutes(r *gin.RouterGroup, settingHandler handlers.SettingHandler) {
	api := r.Group("/setting")
	{
		secretKey := "secret"
		if settingHandler.SettingService.GetConfig() != nil && settingHandler.SettingService.GetConfig().Server.Jwt.SecretKey != "" {
			secretKey = settingHandler.SettingService.GetConfig().Server.Jwt.SecretKey
		}
		authProtected := api.Group("", middleware.AuthMiddleware(secretKey))
		{
			// setting
			authProtected.GET("", settingHandler.GetSetting)
		}
		api.POST("", settingHandler.CreateSetting)
	}
}
