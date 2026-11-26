package routes

import (
	"taskmanager/internal/constants"
	"taskmanager/internal/handlers"
	"taskmanager/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterManagerRoutes registers manager project and task mutation routes.
func RegisterManagerRoutes(api *gin.RouterGroup, jwtAuth *middleware.JWTAuth, handler *handlers.ManagerHandler) {
	protected := api.Group("/")
	protected.Use(jwtAuth.Middleware())

	protected.POST(constants.RouteProjects, jwtAuth.RequireRoles(constants.RoleManager), handler.CreateProject)
	protected.PUT(constants.RouteProjectByID, jwtAuth.RequireRoles(constants.RoleManager), handler.UpdateProject)
	protected.DELETE(constants.RouteProjectByID, jwtAuth.RequireRoles(constants.RoleManager), handler.DeleteProject)
	protected.POST(constants.RouteProjectTasks, jwtAuth.RequireRoles(constants.RoleManager), handler.CreateTask)
	protected.DELETE(constants.RouteTaskByID, jwtAuth.RequireRoles(constants.RoleManager), handler.DeleteTask)
	protected.POST(constants.RouteTaskAssign, jwtAuth.RequireRoles(constants.RoleManager), handler.AssignTask)
	protected.POST(constants.RouteTasksAssignBulk, jwtAuth.RequireRoles(constants.RoleManager), handler.AssignTasks)
	protected.POST(constants.RouteProjectMembers, jwtAuth.RequireRoles(constants.RoleManager), handler.AddProjectMember)
	protected.DELETE(constants.RouteProjectMemberByID, jwtAuth.RequireRoles(constants.RoleManager), handler.RemoveProjectMember)
}
