package services

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
)

type employeeTaskRepositoryStub struct {
	EmployeeTaskRepository
	QueryRepository
	task   models.Task
	member bool
}

func (s *employeeTaskRepositoryStub) GetTask(context.Context, uint) (models.Task, error) {
	return s.task, nil
}

func (s *employeeTaskRepositoryStub) IsProjectMember(context.Context, uint, uint) (bool, error) {
	return s.member, nil
}

func (s *employeeTaskRepositoryStub) UpdateTask(context.Context, uint, map[string]any) (models.Task, error) {
	return models.Task{
		ID:           s.task.ID,
		Status:       constants.EmployeeTaskStatusInProgress,
		ProjectID:    s.task.ProjectID,
		AssignedToID: s.task.AssignedToID,
	}, nil
}

func (s *employeeTaskRepositoryStub) CreateAuditLog(context.Context, *models.AuditLog) error {
	return nil
}

func TestEmployeeCannotUpdateUnassignedTask(t *testing.T) {
	assignee := uint(7)
	taskRepository := &employeeTaskRepositoryStub{
		task: models.Task{
			ID:           1,
			ProjectID:    10,
			AssignedToID: &assignee,
			Status:       constants.EmployeeTaskStatusTodo,
		},
		member: true,
	}
	employeeService := NewEmployeeServiceWithRepositories(taskRepository, taskRepository, taskRepository)

	_, err := employeeService.UpdateAssignedTask(
		context.Background(),
		99,
		1,
		models.Task{Status: constants.EmployeeTaskStatusInProgress},
	)
	if err == nil {
		t.Fatal("expected forbidden error for unassigned employee")
	}
}

func TestEmployeeCanUpdateAssignedTaskStatus(t *testing.T) {
	assignee := uint(7)
	taskRepository := &employeeTaskRepositoryStub{
		task: models.Task{
			ID:           1,
			ProjectID:    10,
			AssignedToID: &assignee,
			Status:       constants.EmployeeTaskStatusTodo,
		},
		member: true,
	}
	employeeService := NewEmployeeServiceWithRepositories(taskRepository, taskRepository, taskRepository)

	updated, err := employeeService.UpdateAssignedTask(
		context.Background(),
		7,
		1,
		models.Task{Status: constants.EmployeeTaskStatusInProgress},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Status != constants.EmployeeTaskStatusInProgress {
		t.Fatalf("expected status %q, got %q", constants.EmployeeTaskStatusInProgress, updated.Status)
	}
}

func TestEmployeeUpdateAssignedTaskLogsErrorAndOutputMessages(t *testing.T) {
	assignee := uint(7)
	taskRepository := &employeeTaskRepositoryStub{
		task: models.Task{
			ID:           1,
			ProjectID:    10,
			AssignedToID: &assignee,
			Status:       constants.EmployeeTaskStatusTodo,
		},
		member: true,
	}
	employeeService := NewEmployeeServiceWithRepositories(taskRepository, taskRepository, taskRepository)

	var buf bytes.Buffer
	prevWriter := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevWriter)
		log.SetFlags(prevFlags)
	})

	_, err := employeeService.UpdateAssignedTask(context.Background(), 7, 1, models.Task{Status: "   "})
	if err == nil || !strings.Contains(err.Error(), constants.ErrorStatusRequired) {
		t.Fatalf("expected required status error, got %v", err)
	}
	if !strings.Contains(buf.String(), constants.LogServiceFailure) || !strings.Contains(buf.String(), constants.ErrorStatusRequired) {
		t.Fatalf("expected service failure log with status required message, got %q", buf.String())
	}

	buf.Reset()
	_, err = employeeService.UpdateAssignedTask(context.Background(), 7, 1, models.Task{Status: constants.EmployeeTaskStatusInProgress})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), constants.LogTaskUpdated) {
		t.Fatalf("expected output log %q, got %q", constants.LogTaskUpdated, buf.String())
	}
}

type authUserRepoStub struct {
	UserRepository
	user models.User
}

func (s *authUserRepoStub) GetUser(context.Context, uint) (models.User, error) {
	return s.user, nil
}

func TestRegisterRejectsElevatedRolesAndRefreshChecksActive(t *testing.T) {
	authService := New(&authUserRepoStub{}, nil)

	if _, err := authService.Register(context.Background(), "Alice", "alice@example.com", "secret123", constants.RoleAdmin); err == nil {
		t.Fatal("expected error when self-registering as admin")
	}

	jwtAuth := authService.jwt
	refreshToken, _, err := jwtAuth.GenerateRefreshToken(7, constants.RoleEmployee, "emp@example.com")
	if err != nil {
		t.Fatalf("unexpected token error: %v", err)
	}
	inactiveAuth := New(&authUserRepoStub{user: models.User{ID: 7, Active: false, RefreshTokenHash: hashToken(refreshToken)}}, jwtAuth)
	if _, err := inactiveAuth.RefreshToken(context.Background(), refreshToken); err == nil {
		t.Fatal("expected error when refreshing token for inactive user")
	}
}
