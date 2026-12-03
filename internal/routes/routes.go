package routes

import (
	"log"
	"net/http"
	"time"

	"taskmanager/internal/constants"
	"taskmanager/internal/handlers"
	"taskmanager/internal/middleware"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

func New(
	sharedService services.SharedUseCase,
	adminService services.AdminUseCase,
	managerService services.ManagerUseCase,
	employeeService services.EmployeeUseCase,
	jwtAuth *middleware.JWTAuth,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.AuditLogger())
	router.Use(middleware.SecurityHeaders())

	handler := &handlers.Handler{Service: sharedService}
	adminHandler := &handlers.AdminHandler{Handler: handler, AdminService: adminService}
	managerHandler := &handlers.ManagerHandler{Handler: handler, ManagerService: managerService}
	employeeHandler := &handlers.EmployeeHandler{Handler: handler, EmployeeService: employeeService}

	if jwtAuth == nil {
		jwtAuth = middleware.NewJWTAuth("")
	}

	router.GET(constants.RouteHealth, handler.Health)

	authRateLimit := middleware.AuthRateLimit(10, time.Minute)

	api := router.Group(constants.RouteAPIBase)
	api.POST(constants.RouteAuthRegister, authRateLimit, handler.Register)
	api.POST(constants.RouteAuthLogin, authRateLimit, handler.Login)
	api.POST(constants.RouteAuthRefresh, authRateLimit, handler.RefreshToken)

	protected := api.Group("/")
	protected.Use(jwtAuth.Middleware())
	protected.GET(constants.RouteAuthMe, handler.Profile)
	protected.GET(constants.RouteRoles, handler.ListRoles)

	RegisterAdminRoutes(api, jwtAuth, adminHandler)
	RegisterManagerRoutes(api, jwtAuth, managerHandler)
	RegisterEmployeeRoutes(api, jwtAuth, employeeHandler)
	registerSharedRoleRoutes(api, jwtAuth, adminHandler, managerHandler, employeeHandler)
	return router
}

func registerSharedRoleRoutes(
	api *gin.RouterGroup,
	jwtAuth *middleware.JWTAuth,
	adminHandler *handlers.AdminHandler,
	managerHandler *handlers.ManagerHandler,
	employeeHandler *handlers.EmployeeHandler,
) {
	protected := api.Group("/")
	protected.Use(jwtAuth.Middleware())

	protected.GET(constants.RouteProjects, jwtAuth.RequireRoles(constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleAdmin:    adminHandler.ListProjects,
		constants.RoleManager:  managerHandler.ListProjects,
		constants.RoleEmployee: employeeHandler.ListProjects,
	}))
	protected.GET(constants.RouteProjectByID, jwtAuth.RequireRoles(constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleAdmin:    adminHandler.GetProject,
		constants.RoleManager:  managerHandler.GetProject,
		constants.RoleEmployee: employeeHandler.GetProject,
	}))
	protected.GET(constants.RouteTasks, jwtAuth.RequireRoles(constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleAdmin:    adminHandler.ListTasks,
		constants.RoleManager:  managerHandler.ListTasks,
		constants.RoleEmployee: employeeHandler.ListAssignedTasks,
	}))
	protected.GET(constants.RouteTaskByID, jwtAuth.RequireRoles(constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleAdmin:    adminHandler.GetTask,
		constants.RoleManager:  managerHandler.GetTask,
		constants.RoleEmployee: employeeHandler.GetTask,
	}))
	protected.PUT(constants.RouteTaskByID, jwtAuth.RequireRoles(constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleManager:  managerHandler.UpdateTask,
		constants.RoleEmployee: employeeHandler.UpdateAssignedTask,
	}))
	protected.GET(constants.RouteTaskComments, jwtAuth.RequireRoles(constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee), dispatchByRole(map[string]gin.HandlerFunc{
		constants.RoleAdmin:    adminHandler.ListComments,
		constants.RoleManager:  managerHandler.ListComments,
		constants.RoleEmployee: employeeHandler.ListComments,
	}))
}

func dispatchByRole(roleHandlers map[string]gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := middleware.CurrentUser(c)
		if !ok {
			log.Printf("%s method=%s url=%s status=%d error=%s", constants.LogRequestFailure, c.Request.Method, middleware.RequestURL(c.Request), http.StatusUnauthorized, constants.ErrorUnauthorized)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": constants.ErrorUnauthorized}})
			return
		}
		target, exists := roleHandlers[claims.Role]
		if !exists || target == nil {
			log.Printf("%s method=%s url=%s status=%d error=%s", constants.LogRequestFailure, c.Request.Method, middleware.RequestURL(c.Request), http.StatusForbidden, constants.ErrorInsufficientPermissions)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": constants.ErrorInsufficientPermissions}})
			return
		}
		target(c)
	}
}
