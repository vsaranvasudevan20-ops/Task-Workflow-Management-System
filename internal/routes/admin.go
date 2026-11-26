package routes

import (
	"taskmanager/internal/constants"
	"taskmanager/internal/handlers"
	"taskmanager/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterAdminRoutes registers administrator-only routes.
func RegisterAdminRoutes(api *gin.RouterGroup, jwtAuth *middleware.JWTAuth, handler *handlers.AdminHandler) {
	protected := api.Group("/")
	protected.Use(jwtAuth.Middleware())

	protected.POST(constants.RouteUsers, jwtAuth.RequireRoles(constants.RoleAdmin), handler.CreateUser)
	protected.PUT(constants.RouteUserByID, jwtAuth.RequireRoles(constants.RoleAdmin), handler.UpdateUser)
	protected.DELETE(constants.RouteUserByID, jwtAuth.RequireRoles(constants.RoleAdmin), handler.DeleteUser)
	protected.GET(constants.RouteAuditLogs, jwtAuth.RequireRoles(constants.RoleAdmin), handler.ListAuditLogs)
	protected.GET(constants.RouteUsers, jwtAuth.RequireRoles(constants.RoleAdmin), handler.ListUsers)
	protected.GET(constants.RouteUserByID, jwtAuth.RequireRoles(constants.RoleAdmin), handler.GetUser)
	protected.GET(constants.RouteUsersByRole, jwtAuth.RequireRoles(constants.RoleAdmin), handler.ListUsersByRole)
}
