package constants_test

import (
	"strings"
	"testing"

	"taskmanager/internal/constants"
)

func assertUniqueNonEmpty(t *testing.T, name string, values []string) {
	t.Helper()
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			t.Fatalf("%s contains an empty constant", name)
		}
		if seen[value] {
			t.Fatalf("%s contains duplicate constant %q", name, value)
		}
		seen[value] = true
	}
}

func TestRoleAndStatusConstants(t *testing.T) {
	assertUniqueNonEmpty(t, "roles", []string{
		constants.RoleAdmin,
		constants.RoleManager,
		constants.RoleEmployee,
	})

	assertUniqueNonEmpty(t, "project statuses", []string{
		constants.ProjectStatusActive,
		constants.ProjectStatusCompleted,
		constants.ProjectStatusArchived,
	})

	assertUniqueNonEmpty(t, "task priorities", []string{
		constants.TaskPriorityLow,
		constants.TaskPriorityMedium,
		constants.TaskPriorityHigh,
	})

	taskStatuses := []string{
		constants.TaskStatusTodo,
		constants.TaskStatusInProgress,
		constants.TaskStatusReview,
		constants.TaskStatusCompleted,
	}
	assertUniqueNonEmpty(t, "task statuses", taskStatuses)

	employeeStatuses := []string{
		constants.EmployeeTaskStatusTodo,
		constants.EmployeeTaskStatusInProgress,
		constants.EmployeeTaskStatusReview,
		constants.EmployeeTaskStatusCompleted,
	}
	for i := range taskStatuses {
		if employeeStatuses[i] != taskStatuses[i] {
			t.Fatalf("employee task status %q does not match task status %q", employeeStatuses[i], taskStatuses[i])
		}
	}
}

func TestRouteAndAuditConstants(t *testing.T) {
	routes := []string{
		constants.RouteHealth,
		constants.RouteAPIBase,
		constants.RouteAuthRegister,
		constants.RouteAuthLogin,
		constants.RouteAuthRefresh,
		constants.RouteAuthMe,
		constants.RouteUsers,
		constants.RouteUserByID,
		constants.RouteProjects,
		constants.RouteProjectByID,
		constants.RouteProjectTasks,
		constants.RouteProjectMembers,
		constants.RouteProjectMemberByID,
		constants.RouteRoles,
		constants.RouteUsersByRole,
		constants.RouteTasks,
		constants.RouteTaskByID,
		constants.RouteTaskAssign,
		constants.RouteTasksAssignBulk,
		constants.RouteTaskComments,
		constants.RouteAuditLogs,
	}
	assertUniqueNonEmpty(t, "routes", routes)
	for _, route := range routes {
		if !strings.HasPrefix(route, "/") {
			t.Fatalf("route %q must start with '/'", route)
		}
	}

	assertUniqueNonEmpty(t, "audit actions", []string{
		constants.AuditTaskCreated,
		constants.AuditTaskUpdated,
		constants.AuditTaskDeleted,
		constants.AuditTaskAssigned,
		constants.AuditTaskCommentAdded,
		constants.AuditProjectMemberAdded,
		constants.AuditProjectMemberRemoved,
	})

	assertUniqueNonEmpty(t, "entities", []string{
		constants.EntityTask,
		constants.EntityProject,
	})
}

func TestLimitsConfigAndMessages(t *testing.T) {
	if constants.MinimumPasswordLength < 8 {
		t.Fatalf("expected MinimumPasswordLength >= 8, got %d", constants.MinimumPasswordLength)
	}
	if constants.PageSizeFallback <= 0 || constants.AuditLimitFallback <= 0 {
		t.Fatal("pagination and audit fallbacks must be positive")
	}
	if constants.AuditLimitFallback > constants.AuditLimitMaximum {
		t.Fatalf("AuditLimitFallback (%d) exceeds AuditLimitMaximum (%d)", constants.AuditLimitFallback, constants.AuditLimitMaximum)
	}
	if !strings.Contains(constants.ErrorFieldRequiredFormat, "%s") {
		t.Fatalf("ErrorFieldRequiredFormat must contain %%s: %q", constants.ErrorFieldRequiredFormat)
	}

	assertUniqueNonEmpty(t, "env keys", []string{
		constants.EnvAppPort,
		constants.EnvGinMode,
		constants.EnvDatabaseURL,
		constants.EnvJWTSecret,
		constants.EnvJWTAccessTTL,
		constants.EnvJWTRefreshTTL,
	})

	if constants.ConfigFile == "" || constants.NotificationTypeOverdue == "" {
		t.Fatal("ConfigFile and NotificationTypeOverdue must not be empty")
	}
}
