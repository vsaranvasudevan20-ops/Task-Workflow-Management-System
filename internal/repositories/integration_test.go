package repositories

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openIntegrationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: set TEST_DATABASE_URL to run against a real database")
	}

	baseDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("failed to connect to TEST_DATABASE_URL: %v", err)
	}

	sqlDB, err := baseDB.DB()
	if err != nil {
		t.Fatalf("failed to obtain sql.DB: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	schemaName := fmt.Sprintf("taskmanager_test_%d", time.Now().UnixNano())
	if err := baseDB.Exec(fmt.Sprintf("CREATE SCHEMA %s", schemaName)).Error; err != nil {
		t.Fatalf("failed to create isolated test schema %s: %v", schemaName, err)
	}
	t.Cleanup(func() {
		_ = baseDB.Exec(fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schemaName)).Error
	})

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("failed to open schema-scoped gorm db: %v", err)
	}
	schemaSQLDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to obtain schema sql.DB: %v", err)
	}
	schemaSQLDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = schemaSQLDB.Close()
	})

	if err := db.Exec(fmt.Sprintf("SET search_path TO %s", schemaName)).Error; err != nil {
		t.Fatalf("failed to set search_path to %s: %v", schemaName, err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.ProjectMember{},
		&models.Task{},
		&models.TaskComment{},
		&models.AuditLog{},
		&models.Notification{},
	); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	return db
}

func TestPostgresIntegrationRepositoriesEndToEnd(t *testing.T) {
	db := openIntegrationTestDB(t)
	ctx := middleware.WithClientIP(context.Background(), "192.0.2.55")

	baseRepo := &Repository{DB: db}
	adminRepo := &AdminRepository{DB: db}
	managerRepo := &ManagerRepository{DB: db}
	employeeRepo := &EmployeeRepository{DB: db}

	mgrUser := &models.Admin{
		Name:         "Manager One",
		Email:        "manager@example.com",
		PasswordHash: "hashed",
		Role:         constants.RoleManager,
		Active:       true,
	}
	if err := adminRepo.CreateUser(ctx, mgrUser); err != nil {
		t.Fatalf("AdminRepository.CreateUser manager failed: %v", err)
	}

	empUser := &models.Admin{
		Name:         "Employee One",
		Email:        "employee@example.com",
		PasswordHash: "hashed",
		Role:         constants.RoleEmployee,
		Active:       true,
	}
	if err := adminRepo.CreateUser(ctx, empUser); err != nil {
		t.Fatalf("AdminRepository.CreateUser employee failed: %v", err)
	}

	exists, err := adminRepo.ExistsUser(ctx, empUser.ID)
	if err != nil || !exists {
		t.Fatalf("expected ExistsUser=true, got %v err=%v", exists, err)
	}

	employees, err := adminRepo.ListUsersByRole(ctx, constants.RoleEmployee)
	if err != nil || len(employees) != 1 || employees[0].Email != "employee@example.com" {
		t.Fatalf("unexpected ListUsersByRole result: %+v err=%v", employees, err)
	}

	byEmail, err := baseRepo.GetUserByEmail(ctx, "manager@example.com")
	if err != nil || byEmail.ID != mgrUser.ID {
		t.Fatalf("GetUserByEmail failed: %+v err=%v", byEmail, err)
	}

	project := &models.Project{
		Name:        "Integration Project",
		Description: "Testing real postgres persistence",
		Status:      constants.ProjectStatusActive,
		CreatedByID: mgrUser.ID,
	}
	if err := managerRepo.CreateProject(ctx, project); err != nil {
		t.Fatalf("ManagerRepository.CreateProject failed: %v", err)
	}

	isMgr, err := managerRepo.IsProjectManager(ctx, project.ID, mgrUser.ID)
	if err != nil || !isMgr {
		t.Fatalf("expected creator to be project manager, got %v err=%v", isMgr, err)
	}

	if err := managerRepo.AddProjectMember(ctx, project.ID, empUser.ID, constants.RoleEmployee); err != nil {
		t.Fatalf("AddProjectMember failed: %v", err)
	}
	isMember, err := employeeRepo.IsProjectMember(ctx, project.ID, empUser.ID)
	if err != nil || !isMember {
		t.Fatalf("expected employee to be project member, got %v err=%v", isMember, err)
	}

	pastDue := time.Now().Add(-2 * time.Hour)
	task := &models.Task{
		Title:       "Overdue Integration Task",
		Description: "Verify queries and locking",
		ProjectID:   project.ID,
		Priority:    constants.TaskPriorityHigh,
		Status:      constants.TaskStatusTodo,
		DueDate:     &pastDue,
		CreatedByID: mgrUser.ID,
	}
	if err := managerRepo.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	assigned, err := managerRepo.AssignTaskTransactional(ctx, task.ID, empUser.ID, mgrUser.ID)
	if err != nil {
		t.Fatalf("AssignTaskTransactional failed: %v", err)
	}
	if assigned.AssignedToID == nil || *assigned.AssignedToID != empUser.ID {
		t.Fatalf("expected task assigned to %d, got %+v", empUser.ID, assigned.AssignedToID)
	}

	auditLogs, err := adminRepo.ListAuditLogs(ctx, 10)
	if err != nil || len(auditLogs) != 1 || auditLogs[0].IPAddress != "192.0.2.55" {
		t.Fatalf("expected audit log with client IP, got %+v err=%v", auditLogs, err)
	}

	updated, err := employeeRepo.UpdateTask(ctx, task.ID, map[string]any{constants.FieldStatus: constants.EmployeeTaskStatusInProgress})
	if err != nil || updated.Status != constants.EmployeeTaskStatusInProgress {
		t.Fatalf("EmployeeRepository.UpdateTask failed: %+v err=%v", updated, err)
	}

	comment := &models.TaskComment{TaskID: task.ID, UserID: empUser.ID, Body: "Started work"}
	if err := employeeRepo.AddComment(ctx, comment); err != nil {
		t.Fatalf("AddComment failed: %v", err)
	}
	comments, err := baseRepo.ListComments(ctx, task.ID)
	if err != nil || len(comments) != 1 || comments[0].Body != "Started work" {
		t.Fatalf("ListComments failed: %+v err=%v", comments, err)
	}

	listed, total, err := baseRepo.ListTasks(ctx, &project.ID, &empUser.ID, constants.TaskStatusInProgress, constants.TaskPriorityHigh, "overdue", "due_date", 1, 10)
	if err != nil || total != 1 || len(listed) != 1 {
		t.Fatalf("ListTasks failed: total=%d len=%d err=%v", total, len(listed), err)
	}

	overdueTasks, err := baseRepo.ListOverdueTasks(ctx)
	if err != nil || len(overdueTasks) != 1 || overdueTasks[0].ID != task.ID {
		t.Fatalf("ListOverdueTasks failed: %+v err=%v", overdueTasks, err)
	}

	notification := &models.Notification{
		UserID:  empUser.ID,
		TaskID:  task.ID,
		Type:    constants.NotificationTypeOverdue,
		Message: "Task is overdue: " + task.Title,
	}
	if err := baseRepo.CreateNotification(ctx, notification); err != nil {
		t.Fatalf("first CreateNotification failed: %v", err)
	}
	duplicateNotification := &models.Notification{
		UserID:  empUser.ID,
		TaskID:  task.ID,
		Type:    constants.NotificationTypeOverdue,
		Message: "Duplicate should be ignored",
	}
	if err := baseRepo.CreateNotification(ctx, duplicateNotification); err != nil {
		t.Fatalf("duplicate CreateNotification should do nothing, got err=%v", err)
	}
	var notifCount int64
	if err := db.Model(&models.Notification{}).Where("task_id = ?", task.ID).Count(&notifCount).Error; err != nil || notifCount != 1 {
		t.Fatalf("expected exactly 1 notification after ON CONFLICT DO NOTHING, got %d err=%v", notifCount, err)
	}

	if err := managerRepo.DeleteTask(ctx, task.ID); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}
	if err := managerRepo.DeleteTask(ctx, task.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound after DeleteTask, got %v", err)
	}

	if err := managerRepo.DeleteProject(ctx, project.ID); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}
}
