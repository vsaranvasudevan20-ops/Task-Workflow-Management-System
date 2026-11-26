package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(context.Context, *models.User) error
	GetUser(context.Context, uint) (models.User, error)
	GetUserByEmail(context.Context, string) (models.User, error)
	UpdateUser(context.Context, uint, map[string]any) (models.User, error)
}

type AdminUserRepository interface {
	CreateUser(context.Context, *models.Admin) error
	GetUser(context.Context, uint) (models.Admin, error)
	UpdateUser(context.Context, uint, map[string]any) (models.Admin, error)
	ListUsers(context.Context) ([]models.Admin, error)
	ListUsersByRole(context.Context, string) ([]models.Admin, error)
	ExistsUser(context.Context, uint) (bool, error)
}

type UserExistenceRepository interface {
	ExistsUser(context.Context, uint) (bool, error)
}

type QueryRepository interface {
	ListProjects(context.Context) ([]models.Project, error)
	GetProject(context.Context, uint) (models.Project, error)
	GetTask(context.Context, uint) (models.Task, error)
	ListTasks(context.Context, *uint, *uint, string, string, string, string, int, int) ([]models.Task, int64, error)
	ListComments(context.Context, uint) ([]models.TaskComment, error)
}

type ProjectRepository interface {
	CreateProject(context.Context, *models.Project) error
	UpdateProject(context.Context, uint, map[string]any) (models.Project, error)
	DeleteProject(context.Context, uint) error
}

type AuditWriter interface {
	CreateAuditLog(context.Context, *models.AuditLog) error
}

type AdminAuditRepository interface {
	ListAuditLogs(context.Context, int) ([]models.AuditLog, error)
}

type ManagerTaskRepository interface {
	UpdateTask(context.Context, uint, map[string]any) (models.Task, error)
	DeleteTask(context.Context, uint) error
	IsProjectMember(context.Context, uint, uint) (bool, error)
	IsProjectManager(context.Context, uint, uint) (bool, error)
	CreateTask(context.Context, *models.Task) error
	AddProjectMember(context.Context, uint, uint, string) error
	RemoveProjectMember(context.Context, uint, uint) error
	AssignTaskTransactional(context.Context, uint, uint, uint) (models.Task, error)
}

type EmployeeTaskRepository interface {
	UpdateTask(context.Context, uint, map[string]any) (models.Task, error)
	IsProjectMember(context.Context, uint, uint) (bool, error)
	AddComment(context.Context, *models.TaskComment) error
}

type TokenPair struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type AssignmentResult struct {
	TaskID  uint   `json:"task_id"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

type RoleDetails struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type Service struct {
	users UserRepository
	jwt   *middleware.JWTAuth
}

func New(users UserRepository, jwt *middleware.JWTAuth) *Service {
	if jwt == nil {
		jwt = middleware.NewJWTAuth(constants.DefaultJWTSecret)
	}
	return &Service{users: users, jwt: jwt}
}

func (s *Service) Register(ctx context.Context, name, email, password, role string) (models.User, error) {
	log.Printf("%s service=auth method=Register", constants.LogServiceOperation)
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	role = strings.TrimSpace(role)
	if err := requiredString(constants.FieldName, name); err != nil {
		return logServiceResult("auth", "Register", models.User{}, err)
	}
	if err := requiredString(constants.FieldEmail, email); err != nil {
		return logServiceResult("auth", "Register", models.User{}, err)
	}
	if err := requiredString(constants.FieldPassword, password); err != nil {
		return logServiceResult("auth", "Register", models.User{}, err)
	}
	if len(password) < constants.MinimumPasswordLength {
		return logServiceResult("auth", "Register", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorPasswordTooShort))
	}
	if !validEmail(email) {
		return logServiceResult("auth", "Register", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorValidEmailRequired))
	}
	if role == "" {
		role = constants.RoleEmployee
	}
	if !oneOf(role, constants.RoleAdmin, constants.RoleManager, constants.RoleEmployee) {
		return logServiceResult("auth", "Register", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorRoleMustBeKnown))
	}
	if role != constants.RoleEmployee {
		return logServiceResult("auth", "Register", models.User{}, fmt.Errorf("%w: %s", ErrForbidden, constants.ErrorInsufficientPermissions))
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return logServiceResult("auth", "Register", models.User{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorUnableToHashPassword))
	}
	user := models.User{Name: name, Email: email, PasswordHash: string(passwordHash), Role: role, Active: true}
	if err := s.users.CreateUser(ctx, &user); err != nil {
		return logServiceResult("auth", "Register", models.User{}, err)
	}
	log.Printf("%s user_id=%d role=%s", constants.LogUserRegistered, user.ID, user.Role)
	user.PasswordHash = ""
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (TokenPair, error) {
	log.Printf("%s service=auth method=Login", constants.LogServiceOperation)
	email = strings.ToLower(strings.TrimSpace(email))
	if err := requiredString(constants.FieldEmail, email); err != nil {
		return logServiceResult("auth", "Login", TokenPair{}, err)
	}
	if err := requiredString(constants.FieldPassword, password); err != nil {
		return logServiceResult("auth", "Login", TokenPair{}, err)
	}
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		return logServiceResult("auth", "Login", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorInvalidCredentials))
	}
	if !user.Active {
		return logServiceResult("auth", "Login", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorInactiveAccount))
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return logServiceResult("auth", "Login", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorInvalidCredentials))
	}
	pair, err := s.issueTokens(user)
	if err == nil {
		log.Printf("%s user_id=%d", constants.LogUserAuthenticated, user.ID)
	}
	return logServiceResult("auth", "Login", pair, err)
}

func (s *Service) RefreshToken(ctx context.Context, token string) (TokenPair, error) {
	log.Printf("%s service=auth method=RefreshToken", constants.LogServiceOperation)
	if s.jwt == nil {
		return logServiceResult("auth", "RefreshToken", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorTokenServiceUnavailable))
	}
	claims, err := s.jwt.ValidateRefreshToken(token)
	if err != nil {
		return logServiceResult("auth", "RefreshToken", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorInvalidRefreshToken))
	}
	user, err := s.users.GetUser(ctx, claims.UserID)
	if err != nil {
		return logServiceResult("auth", "RefreshToken", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorUserNotFound))
	}
	if !user.Active {
		return logServiceResult("auth", "RefreshToken", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorInactiveAccount))
	}
	if user.RefreshTokenHash == "" || hashToken(token) != user.RefreshTokenHash {
		return logServiceResult("auth", "RefreshToken", TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorRefreshTokenRevoked))
	}
	pair, err := s.issueTokens(user)
	if err == nil {
		log.Printf("%s user_id=%d", constants.LogTokenRefreshed, user.ID)
	}
	return logServiceResult("auth", "RefreshToken", pair, err)
}

func (s *Service) issueTokens(user models.User) (TokenPair, error) {
	if s.jwt == nil {
		return TokenPair{}, fmt.Errorf("%w: %s", ErrUnauthorized, constants.ErrorTokenServiceUnavailable)
	}
	accessToken, accessExp, err := s.jwt.GenerateAccessToken(user.ID, user.Role, user.Email)
	if err != nil {
		return TokenPair{}, err
	}
	refreshToken, refreshExp, err := s.jwt.GenerateRefreshToken(user.ID, user.Role, user.Email)
	if err != nil {
		return TokenPair{}, err
	}
	if _, err := s.users.UpdateUser(context.Background(), user.ID, map[string]any{constants.FieldRefreshTokenHash: hashToken(refreshToken)}); err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: accessToken, RefreshToken: refreshToken, AccessExpiresAt: accessExp, RefreshExpiresAt: refreshExp}, nil
}

func (s *Service) Profile(ctx context.Context, id uint) (models.User, error) {
	log.Printf("%s service=auth method=Profile user_id=%d", constants.LogServiceOperation, id)
	user, err := s.users.GetUser(ctx, id)
	if err != nil {
		return logServiceResult("auth", "Profile", models.User{}, err)
	}
	user.PasswordHash = ""
	user.RefreshTokenHash = ""
	return user, nil
}

func (s *Service) Roles() []RoleDetails {
	log.Printf("%s service=auth method=Roles", constants.LogServiceOperation)
	return []RoleDetails{
		{Name: constants.RoleAdmin, Description: "Full system access", Permissions: []string{"manage users", "manage projects", "manage tasks", "view audit logs"}},
		{Name: constants.RoleManager, Description: "Manage projects and tasks", Permissions: []string{"manage projects", "manage project members", "manage tasks"}},
		{Name: constants.RoleEmployee, Description: "Manage assigned tasks", Permissions: []string{"view projects", "view assigned tasks", "update assigned tasks", "comment on tasks"}},
	}
}

func hashToken(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func oneOf(value string, choices ...string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

type SharedUseCase interface {
	Register(context.Context, string, string, string, string) (models.User, error)
	Login(context.Context, string, string) (TokenPair, error)
	RefreshToken(context.Context, string) (TokenPair, error)
	Profile(context.Context, uint) (models.User, error)
	Roles() []RoleDetails
}
