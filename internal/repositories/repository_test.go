package repositories

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"

	"gorm.io/gorm"
)

func captureRepoLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prevWriter := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevWriter)
		log.SetFlags(prevFlags)
	})
	return &buf
}

func hasRecordedSQL(state *mockDBState, substrings ...string) bool {
	state.mu.Lock()
	defer state.mu.Unlock()
	for _, entry := range state.recorded {
		if entry.SQL == "" {
			continue
		}
		upper := strings.ToUpper(entry.SQL)
		matched := true
		for _, sub := range substrings {
			if !strings.Contains(upper, strings.ToUpper(sub)) {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func TestRepositoryCreateAuditLogInjectsIPFromContext(t *testing.T) {
	db, state := openMockGormDB(t)
	repo := &Repository{DB: db}
	state.pushQuery([]string{"id"}, driverValue(int64(42)))

	ctx := middleware.WithClientIP(context.Background(), "203.0.113.10")
	entry := &models.AuditLog{
		ActorID:    1,
		Action:     constants.AuditTaskCreated,
		EntityType: constants.EntityTask,
		EntityID:   9,
	}

	if err := repo.CreateAuditLog(ctx, entry); err != nil {
		t.Fatalf("CreateAuditLog failed: %v", err)
	}
	if entry.IPAddress != "203.0.113.10" {
		t.Fatalf("expected IPAddress 203.0.113.10, got %q", entry.IPAddress)
	}
	if !hasRecordedSQL(state, `INSERT INTO "audit_logs"`) {
		t.Fatalf("expected insert into audit_logs, got %+v", state.recorded)
	}
}

func TestRepositoryListTasksAppliesFiltersSortingAndPagination(t *testing.T) {
	db, state := openMockGormDB(t)
	repo := &Repository{DB: db}

	projectID := uint(3)
	assigneeID := uint(8)

	state.pushQuery([]string{"count"}, driverValue(int64(1)))
	state.pushQuery(
		[]string{"id", "title", "project_id", "assigned_to_id", "status", "priority"},
		driverValue(int64(15), "Build API", int64(3), int64(8), constants.TaskStatusInProgress, constants.TaskPriorityHigh),
	)
	state.pushQuery([]string{"id", "name", "email"}, driverValue(int64(8), "Bob", "bob@example.com"))
	state.pushQuery([]string{"id", "name"}, driverValue(int64(3), "Core"))

	tasks, total, err := repo.ListTasks(
		context.Background(),
		&projectID,
		&assigneeID,
		constants.TaskStatusInProgress,
		constants.TaskPriorityHigh,
		"API",
		"due_date",
		2,
		10,
	)
	if err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}
	if total != 1 || len(tasks) != 1 || tasks[0].Title != "Build API" {
		t.Fatalf("unexpected ListTasks result: total=%d tasks=%+v", total, tasks)
	}

	if !hasRecordedSQL(
		state,
		"project_id =",
		"assigned_to_id =",
		"status =",
		"priority =",
		"title ILIKE",
		"due_date ASC NULLS LAST",
		"LIMIT",
		"OFFSET",
	) {
		t.Fatalf("expected filtered/sorted/paginated task query, got %+v", state.recorded)
	}
}

func TestRepositoryNotificationsUseConflictDoNothingAndOverdueFilter(t *testing.T) {
	db, state := openMockGormDB(t)
	repo := &Repository{DB: db}

	state.pushQuery([]string{"id"}, driverValue(int64(1)))
	err := repo.CreateNotification(context.Background(), &models.Notification{
		UserID:  2,
		TaskID:  5,
		Type:    constants.NotificationTypeOverdue,
		Message: "Task is overdue: Check",
	})
	if err != nil {
		t.Fatalf("CreateNotification failed: %v", err)
	}
	if !hasRecordedSQL(state, "ON CONFLICT", "DO NOTHING") {
		t.Fatalf("expected ON CONFLICT DO NOTHING clause, got %+v", state.recorded)
	}

	state.pushQuery(
		[]string{"id", "title", "status"},
		driverValue(int64(9), "Late Task", constants.TaskStatusTodo),
	)
	tasks, err := repo.ListOverdueTasks(context.Background())
	if err != nil {
		t.Fatalf("ListOverdueTasks failed: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != 9 {
		t.Fatalf("unexpected overdue tasks: %+v", tasks)
	}
	if !hasRecordedSQL(state, "due_date IS NOT NULL AND due_date < NOW() AND status <>") {
		t.Fatalf("expected overdue query filter, got %+v", state.recorded)
	}
}

func TestManagerRepositoryDeleteAndRemoveReturnNotFoundOnZeroRows(t *testing.T) {
	logs := captureRepoLogs(t)
	db, state := openMockGormDB(t)
	mgr := &ManagerRepository{DB: db}

	state.pushExec(0, nil)
	if err := mgr.DeleteProject(context.Background(), 99); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound for DeleteProject, got %v", err)
	}

	state.pushExec(0, nil)
	if err := mgr.DeleteTask(context.Background(), 99); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound for DeleteTask, got %v", err)
	}

	state.pushExec(0, nil)
	if err := mgr.RemoveProjectMember(context.Background(), 1, 99); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected ErrRecordNotFound for RemoveProjectMember, got %v", err)
	}

	if !strings.Contains(logs.String(), constants.LogRepositoryFailure) {
		t.Fatalf("expected repository failure log, got %q", logs.String())
	}
}

func TestManagerRepositoryCreateProjectAndAssignTaskTransactional(t *testing.T) {
	db, state := openMockGormDB(t)
	mgr := &ManagerRepository{DB: db}

	state.pushQuery([]string{"id"}, driverValue(int64(10)))
	state.pushExec(1, nil)
	project := &models.Project{Name: "Alpha", CreatedByID: 4}
	if err := mgr.CreateProject(context.Background(), project); err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if state.txStarts != 1 || state.txCommits != 1 || state.txRollbacks != 0 {
		t.Fatalf("expected 1 committed transaction, got starts=%d commits=%d rollbacks=%d", state.txStarts, state.txCommits, state.txRollbacks)
	}

	state.pushQuery([]string{"id", "project_id", "assigned_to_id"}, driverValue(int64(5), int64(10), int64(2)))
	state.pushExec(1, nil)
	state.pushQuery([]string{"id"}, driverValue(int64(77)))
	state.pushQuery([]string{"id", "project_id", "assigned_to_id", "title"}, driverValue(int64(5), int64(10), int64(6), "Fix bug"))
	state.pushQuery([]string{"id", "name"}, driverValue(int64(6), "Dev"))
	state.pushQuery([]string{"id", "name"}, driverValue(int64(10), "Alpha"))

	ctx := middleware.WithClientIP(context.Background(), "198.51.100.2")
	task, err := mgr.AssignTaskTransactional(ctx, 5, 6, 4)
	if err != nil {
		t.Fatalf("AssignTaskTransactional failed: %v", err)
	}
	if task.ID != 5 || task.AssignedToID == nil || *task.AssignedToID != 6 {
		t.Fatalf("unexpected assigned task: %+v", task)
	}
	if state.txStarts != 2 || state.txCommits != 2 {
		t.Fatalf("expected second committed transaction, got starts=%d commits=%d", state.txStarts, state.txCommits)
	}

	foundForUpdate := false
	for _, q := range state.recorded {
		if strings.Contains(strings.ToUpper(q.SQL), "FOR UPDATE") {
			foundForUpdate = true
			break
		}
	}
	if !foundForUpdate {
		t.Fatal("expected FOR UPDATE lock query inside AssignTaskTransactional")
	}
}

func TestAdminAndEmployeeRepositories(t *testing.T) {
	db, state := openMockGormDB(t)
	adminRepo := &AdminRepository{DB: db}
	empRepo := &EmployeeRepository{DB: db}

	state.pushQuery([]string{"count"}, driverValue(int64(1)))
	exists, err := adminRepo.ExistsUser(context.Background(), 3)
	if err != nil || !exists {
		t.Fatalf("expected ExistsUser=true, got exists=%v err=%v", exists, err)
	}

	state.pushQuery([]string{"id", "action"}, driverValue(int64(1), constants.AuditTaskUpdated))
	logs, err := adminRepo.ListAuditLogs(context.Background(), 25)
	if err != nil || len(logs) != 1 {
		t.Fatalf("expected 1 audit log, got len=%d err=%v", len(logs), err)
	}

	state.pushQuery([]string{"count"}, driverValue(int64(1)))
	isMember, err := empRepo.IsProjectMember(context.Background(), 10, 6)
	if err != nil || !isMember {
		t.Fatalf("expected IsProjectMember=true, got %v err=%v", isMember, err)
	}

	state.pushQuery([]string{"id"}, driverValue(int64(12)))
	comment := &models.TaskComment{TaskID: 5, UserID: 6, Body: "Working on it"}
	if err := empRepo.AddComment(context.Background(), comment); err != nil {
		t.Fatalf("AddComment failed: %v", err)
	}
}

func TestRepositoryLogsAndReturnsQueryErrors(t *testing.T) {
	logs := captureRepoLogs(t)
	db, state := openMockGormDB(t)
	repo := &Repository{DB: db}

	queryErr := errors.New("connection lost")
	state.pushQueryErr(queryErr)
	if _, _, err := repo.ListTasks(context.Background(), nil, nil, "", "", "", "", 1, 10); !errors.Is(err, queryErr) {
		t.Fatalf("expected ListTasks error %v, got %v", queryErr, err)
	}
	if !strings.Contains(logs.String(), "ListTasks.Count") {
		t.Fatalf("expected ListTasks.Count failure log, got %q", logs.String())
	}

	logs.Reset()
	state.pushQueryErr(queryErr)
	if _, err := repo.ListOverdueTasks(context.Background()); !errors.Is(err, queryErr) {
		t.Fatalf("expected ListOverdueTasks error %v, got %v", queryErr, err)
	}
	if !strings.Contains(logs.String(), "ListOverdueTasks") {
		t.Fatalf("expected ListOverdueTasks failure log, got %q", logs.String())
	}
}
