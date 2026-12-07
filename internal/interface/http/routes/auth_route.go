package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/sixgillkrahs/backend-business-chat/internal/interface/http/handlers"
	"github.com/sixgillkrahs/backend-business-chat/internal/interface/http/middleware"
)

func AuthRoutes(r *gin.RouterGroup, authHandler handlers.AuthHandler) {
	api := r.Group("/auth")
	{
		//auth
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
		api.POST("/refresh-token", authHandler.RefreshToken)
		api.GET("/oauth/github/url", authHandler.GetGitHubAuthURL)
		api.POST("/oauth/github", authHandler.GitHubOAuthCallback)
		api.GET("/oauth/github/callback", authHandler.GitHubOAuthCallback)

		// GitHub Repository & Issue operations (Authenticated)
		secretKey := "secret"
		if authHandler.AuthService.GetConfig() != nil && authHandler.AuthService.GetConfig().Server.Jwt.SecretKey != "" {
			secretKey = authHandler.AuthService.GetConfig().Server.Jwt.SecretKey
		}
		authProtected := api.Group("", middleware.AuthMiddleware(secretKey))
		{
			authProtected.GET("/oauth/github/repos", authHandler.GetGitHubRepositories)
			authProtected.POST("/oauth/github/repos/:owner/:repo/issues", authHandler.CreateGitHubIssue)
			authProtected.GET("/actions", authHandler.ListActions)
			authProtected.GET("/resources", authHandler.ListResources)

			// policies
			authProtected.GET("/policies", authHandler.ListPolicies)
			authProtected.POST("/policies", authHandler.CreatePolicy)
			authProtected.GET("/policies/:id", authHandler.GetPolicyById)
			authProtected.PUT("/policies/:id", authHandler.UpdatePolicyById)
			authProtected.DELETE("/policies/:id", authHandler.DeletePolicyById)

			// permissions
			authProtected.GET("/permissions", authHandler.ListPermissions)
			authProtected.POST("/permissions", authHandler.CreatePermission)
			authProtected.GET("/permissions/:id", authHandler.GetPermissionById)
			authProtected.PUT("/permissions/:id", authHandler.UpdatePermissionById)
			authProtected.DELETE("/permissions/:id", authHandler.DeletePermissionById)

			// roles
			authProtected.GET("/roles", authHandler.ListRoles)
			authProtected.POST("/roles", authHandler.CreateRole)
			authProtected.PUT("/roles/:id", authHandler.UpdateRoleById)
			authProtected.PATCH("/roles/:id/status", authHandler.UpdateRoleStatus)
			authProtected.PATCH("/roles/:id/deactivate", authHandler.DeactivateRoleById)
			authProtected.DELETE("/roles/:id", authHandler.DeleteRoleById)

			// users
			authProtected.GET("/users", authHandler.ListUsers)
			authProtected.POST("/users", authHandler.CreateUser)
			authProtected.GET("/users/:id", authHandler.GetUserById)
			authProtected.PUT("/users/:id", authHandler.UpdateUserById)
			authProtected.DELETE("/users/:id", authHandler.DeleteUserById)
		}
	}
}
