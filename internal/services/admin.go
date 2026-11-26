package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// AdminUseCase is the administrator-facing application contract.
type AdminUseCase interface {
	CreateUser(context.Context, string, string, string, string) (models.User, error)
	UpdateUser(context.Context, uint, *string, *string, *string, *bool) (models.User, error)
	DeleteUser(context.Context, uint) error
	ListAuditLogs(context.Context, int) ([]models.AuditLog, error)
	ListUsers(context.Context) ([]models.User, error)
	GetUser(context.Context, uint) (models.User, error)
	ListUsersByRole(context.Context, string) ([]models.User, error)
	ListProjects(context.Context) ([]models.Project, error)
	GetProject(context.Context, uint) (models.Project, error)
	ListTasks(context.Context, string, string, string, string, int, int) ([]models.Task, int64, error)
	GetTask(context.Context, uint) (models.Task, error)
	ListComments(context.Context, uint) ([]models.TaskComment, error)
}

// AdminService owns administrator user and audit use cases.
type AdminService struct {
	users   AdminUserRepository
	queries QueryRepository
	audits  AdminAuditRepository
}

func NewAdminServiceWithRepositories(users AdminUserRepository, queries QueryRepository, audits AdminAuditRepository) *AdminService {
	return &AdminService{users: users, queries: queries, audits: audits}
}

func (s *AdminService) CreateUser(ctx context.Context, name, email, password, role string) (models.User, error) {
	log.Printf("%s service=admin method=CreateUser", constants.LogServiceOperation)
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	role = strings.TrimSpace(role)
	if err := requiredString(constants.FieldName, name); err != nil {
		return logServiceResult("admin", "CreateUser", models.User{}, err)
	}
	if err := requiredString(constants.FieldEmail, email); err != nil {
		return logServiceResult("admin", "CreateUser", models.User{}, err)
	}
	if err := requiredString(constants.FieldPassword, password); err != nil {
		return logServiceResult("admin", "CreateUser", models.User{}, err)
	}
	if len(password) < constants.MinimumPasswordLength {
		return logServiceResult("admin", "CreateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorPasswordTooShort))
	}
	if !validEmail(email) {
		return logServiceResult("admin", "CreateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorValidEmailRequired))
	}
	if role == "" {
		role = constants.RoleEmployee
	}
	if !oneOf(role, constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee) {
		return logServiceResult("admin", "CreateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorRoleMustBeKnown))
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return logServiceResult("admin", "CreateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorUnableToHashPassword))
	}
	user := models.Admin{Name: name, Email: email, PasswordHash: string(passwordHash), Role: role, Active: true}
	if err := s.users.CreateUser(ctx, &user); err != nil {
		return logServiceResult("admin", "CreateUser", models.User{}, err)
	}
	log.Printf("%s user_id=%d role=%s", constants.LogUserRegistered, user.ID, user.Role)
	result := models.User(user)
	result.PasswordHash = ""
	return result, nil
}

func (s *AdminService) UpdateUser(ctx context.Context, id uint, name, email, role *string, active *bool) (models.User, error) {
	log.Printf("%s service=admin method=UpdateUser user_id=%d", constants.LogServiceOperation, id)
	updates := map[string]any{}
	if name != nil {
		if err := requiredString(constants.FieldName, *name); err != nil {
			return logServiceResult("admin", "UpdateUser", models.User{}, err)
		}
		updates[constants.FieldName] = strings.TrimSpace(*name)
	}
	if email != nil {
		normalizedEmail := strings.ToLower(strings.TrimSpace(*email))
		if err := requiredString(constants.FieldEmail, normalizedEmail); err != nil {
			return logServiceResult("admin", "UpdateUser", models.User{}, err)
		}
		if !validEmail(normalizedEmail) {
			return logServiceResult("admin", "UpdateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorValidEmailRequired))
		}
		updates[constants.FieldEmail] = normalizedEmail
	}
	if role != nil {
		if !oneOf(*role, constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee) {
			return logServiceResult("admin", "UpdateUser", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidRole))
		}
		updates[constants.FieldRoleParam] = *role
	}
	if active != nil {
		updates[constants.FieldActive] = *active
	}
	if len(updates) == 0 {
		user, err := s.users.GetUser(ctx, id)
		return logServiceResult("admin", "UpdateUser", models.User(user), err)
	}
	user, err := s.users.UpdateUser(ctx, id, updates)
	if err == nil {
		log.Printf("%s user_id=%d", constants.LogUserUpdated, id)
	}
	return logServiceResult("admin", "UpdateUser", models.User(user), err)
}

func (s *AdminService) DeleteUser(ctx context.Context, id uint) error {
	log.Printf("%s service=admin method=DeleteUser user_id=%d", constants.LogServiceOperation, id)
	_, err := s.users.UpdateUser(ctx, id, map[string]any{constants.FieldActive: false})
	if err == nil {
		log.Printf("%s user_id=%d", constants.LogUserDisabled, id)
	}
	return logServiceError("admin", "DeleteUser", err)
}

func (s *AdminService) ListAuditLogs(ctx context.Context, limit int) ([]models.AuditLog, error) {
	log.Printf("%s service=admin method=ListAuditLogs", constants.LogServiceOperation)
	if limit < 1 {
		limit = constants.AuditLimitFallback
	}
	if limit > constants.AuditLimitMaximum {
		limit = constants.AuditLimitMaximum
	}
	logs, err := s.audits.ListAuditLogs(ctx, limit)
	return logServiceResult("admin", "ListAuditLogs", logs, err)
}

func (s *AdminService) ListUsers(ctx context.Context) ([]models.User, error) {
	log.Printf("%s service=admin method=ListUsers", constants.LogServiceOperation)
	admins, err := s.users.ListUsers(ctx)
	users := make([]models.User, len(admins))
	for index, admin := range admins {
		users[index] = models.User(admin)
	}
	return logServiceResult("admin", "ListUsers", users, err)
}

func (s *AdminService) GetUser(ctx context.Context, id uint) (models.User, error) {
	log.Printf("%s service=admin method=GetUser user_id=%d", constants.LogServiceOperation, id)
	user, err := s.users.GetUser(ctx, id)
	return logServiceResult("admin", "GetUser", models.User(user), err)
}

func (s *AdminService) ListUsersByRole(ctx context.Context, role string) ([]models.User, error) {
	log.Printf("%s service=admin method=ListUsersByRole", constants.LogServiceOperation)
	role = strings.TrimSpace(role)
	if !oneOf(role, constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee) {
		return logServiceResult("admin", "ListUsersByRole", []models.User(nil), fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidRole))
	}
	admins, err := s.users.ListUsersByRole(ctx, role)
	users := make([]models.User, len(admins))
	for index, admin := range admins {
		users[index] = models.User(admin)
	}
	return logServiceResult("admin", "ListUsersByRole", users, err)
}

func (s *AdminService) ListProjects(ctx context.Context) ([]models.Project, error) {
	log.Printf("%s service=admin method=ListProjects", constants.LogServiceOperation)
	projects, err := s.queries.ListProjects(ctx)
	return logServiceResult("admin", "ListProjects", projects, err)
}

func (s *AdminService) GetProject(ctx context.Context, id uint) (models.Project, error) {
	log.Printf("%s service=admin method=GetProject project_id=%d", constants.LogServiceOperation, id)
	project, err := s.queries.GetProject(ctx, id)
	return logServiceResult("admin", "GetProject", project, err)
}

func (s *AdminService) ListTasks(ctx context.Context, status, priority, search, sortBy string, page, pageSize int) ([]models.Task, int64, error) {
	log.Printf("%s service=admin method=ListTasks", constants.LogServiceOperation)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = constants.PageSizeFallback
	}
	tasks, total, err := s.queries.ListTasks(ctx, nil, nil, status, priority, search, sortBy, page, pageSize)
	return tasks, total, logServiceError("admin", "ListTasks", err)
}

func (s *AdminService) GetTask(ctx context.Context, id uint) (models.Task, error) {
	log.Printf("%s service=admin method=GetTask task_id=%d", constants.LogServiceOperation, id)
	task, err := s.queries.GetTask(ctx, id)
	return logServiceResult("admin", "GetTask", task, err)
}

func (s *AdminService) ListComments(ctx context.Context, taskID uint) ([]models.TaskComment, error) {
	log.Printf("%s service=admin method=ListComments task_id=%d", constants.LogServiceOperation, taskID)
	comments, err := s.queries.ListComments(ctx, taskID)
	return logServiceResult("admin", "ListComments", comments, err)
}
