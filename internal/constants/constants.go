package constants

// Token types and authentication context keys.
const (
	TokenTypeAccess     = "access"
	TokenTypeRefresh    = "refresh"
	ContextRole         = "role"
	ContextUserID       = "auth_user_id"
	ContextUserRole     = "auth_user_role"
	ContextUserEmail    = "auth_user_email"
	HeaderAuthorization = "Authorization"
	BearerScheme        = "Bearer"
)

// HTTP routes.
const (
	RouteHealth            = "/health"
	RouteAPIBase           = "/api/v1"
	RouteAuthRegister      = "/auth/register"
	RouteAuthLogin         = "/auth/login"
	RouteAuthRefresh       = "/auth/refresh"
	RouteAuthMe            = "/auth/me"
	RouteUsers             = "/users"
	RouteUserByID          = "/users/:id"
	RouteProjects          = "/projects"
	RouteProjectByID       = "/projects/:id"
	RouteProjectTasks      = "/projects/:id/tasks"
	RouteProjectMembers    = "/projects/:id/members"
	RouteProjectMemberByID = "/projects/:id/members/:user_id"
	RouteRoles             = "/roles"
	RouteUsersByRole       = "/roles/:role/users"
	RouteTasks             = "/tasks"
	RouteTaskByID          = "/tasks/:id"
	RouteTaskAssign        = "/tasks/:id/assign"
	RouteTasksAssignBulk   = "/tasks/assign/bulk"
	RouteTaskComments      = "/tasks/:id/comments"
	RouteAuditLogs         = "/audit-logs"
)

// Route, request, query, and context field names.
const (
	FieldID               = "id"
	FieldUserID           = "user_id"
	FieldRoleParam        = "role"
	FieldName             = "name"
	FieldEmail            = "email"
	FieldPassword         = "password"
	FieldActive           = "active"
	FieldCreatedByID      = "created_by_id"
	FieldRefreshTokenHash = "refresh_token_hash"
	FieldTitle            = "title"
	FieldDescription      = "description"
	FieldStatus           = "status"
	FieldPriority         = "priority"
	FieldSearch           = "search"
	FieldSort             = "sort"
	FieldPage             = "page"
	FieldPageSize         = "page_size"
	FieldLimit            = "limit"
	FieldAssignedToID     = "assigned_to_id"
	FieldProjectID        = "project_id"
	FieldStartDate        = "start_date"
	FieldEndDate          = "end_date"
	FieldDueDate          = "due_date"
	FieldBody             = "body"
	FieldTaskIDs          = "task_ids"
	FieldAssigneeID       = "assignee_id"
	FieldCreatedAt        = "created_at"
)

// Defaults and limits.
const (
	DefaultJWTSecret      = "task-manager-default-secret"
	DefaultPage           = "1"
	DefaultPageSize       = "20"
	DefaultAuditLimit     = "50"
	MinimumPasswordLength = 8
	PageSizeFallback      = 100
	AuditLimitFallback    = 50
	AuditLimitMaximum     = 500
	HealthStatusOK        = "ok"
)

// Configuration keys.
const (
	EnvAppPort       = "APP_PORT"
	EnvGinMode       = "GIN_MODE"
	EnvDatabaseURL   = "DATABASE_URL"
	EnvJWTSecret     = "JWT_SECRET"
	EnvJWTAccessTTL  = "JWT_ACCESS_TTL"
	EnvJWTRefreshTTL = "JWT_REFRESH_TTL"
	ConfigFile       = "config.yml"
)

// Notification values.
const NotificationTypeOverdue = "overdue"
