package routes

import (
	"taskmanager/internal/constants"
	"taskmanager/internal/handlers"
	"taskmanager/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterEmployeeRoutes registers employee task update and comment routes.
func RegisterEmployeeRoutes(api *gin.RouterGroup, jwtAuth *middleware.JWTAuth, handler *handlers.EmployeeHandler) {
	protected := api.Group("/")
	protected.Use(jwtAuth.Middleware())

	protected.POST(constants.RouteTaskComments, jwtAuth.RequireRoles(constants.RoleEmployee), handler.AddComment)
	protected.PATCH(constants.RouteTaskByID, jwtAuth.RequireRoles(constants.RoleEmployee), handler.UpdateAssignedTask)
}
