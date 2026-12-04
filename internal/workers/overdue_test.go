package workers

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
)

type stubOverdueRepo struct {
	mu            sync.Mutex
	tasks         []models.Task
	listErr       error
	createErr     error
	notifications []*models.Notification
	listCalls     int
	listCh        chan struct{}
}

func (s *stubOverdueRepo) ListOverdueTasks(context.Context) ([]models.Task, error) {
	s.mu.Lock()
	s.listCalls++
	tasks := append([]models.Task(nil), s.tasks...)
	err := s.listErr
	ch := s.listCh
	s.mu.Unlock()

	if ch != nil {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	return tasks, err
}

func (s *stubOverdueRepo) CreateNotification(_ context.Context, notification *models.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.createErr != nil {
		return s.createErr
	}
	copyVal := *notification
	s.notifications = append(s.notifications, &copyVal)
	return nil
}

type synchronizedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *synchronizedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *synchronizedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *synchronizedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

func captureWorkerLogs(t *testing.T) *synchronizedBuffer {
	t.Helper()
	var buf synchronizedBuffer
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

func TestProcessOverdueTasksCreatesNotificationsForAssignedTasks(t *testing.T) {
	userA := uint(11)
	userB := uint(22)
	repo := &stubOverdueRepo{
		tasks: []models.Task{
			{ID: 1, Title: "Unassigned Task", AssignedToID: nil},
			{ID: 2, Title: "Prepare Release", AssignedToID: &userA},
			{ID: 3, Title: "Review PR", AssignedToID: &userB},
		},
	}

	processOverdueTasks(context.Background(), repo)

	if len(repo.notifications) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(repo.notifications))
	}
	if repo.notifications[0].UserID != 11 || repo.notifications[0].TaskID != 2 || repo.notifications[0].Type != constants.NotificationTypeOverdue {
		t.Fatalf("unexpected first notification: %+v", repo.notifications[0])
	}
	if repo.notifications[0].Message != "Task is overdue: Prepare Release" {
		t.Fatalf("unexpected notification message: %q", repo.notifications[0].Message)
	}
	if repo.notifications[1].UserID != 22 || repo.notifications[1].TaskID != 3 {
		t.Fatalf("unexpected second notification: %+v", repo.notifications[1])
	}
}

func TestProcessOverdueTasksHandlesNilRepoAndErrors(t *testing.T) {
	logs := captureWorkerLogs(t)
	processOverdueTasks(context.Background(), nil)
	if !strings.Contains(logs.String(), constants.LogOverdueQueryFailure) || !strings.Contains(logs.String(), constants.ErrorTaskRepositoryUnavailable) {
		t.Fatalf("expected nil repo failure log, got %q", logs.String())
	}

	logs.Reset()
	repo := &stubOverdueRepo{listErr: errors.New("query failed")}
	processOverdueTasks(context.Background(), repo)
	if !strings.Contains(logs.String(), constants.LogOverdueQueryFailure) {
		t.Fatalf("expected query failure log, got %q", logs.String())
	}

	logs.Reset()
	assignee := uint(5)
	repo = &stubOverdueRepo{
		tasks:     []models.Task{{ID: 9, Title: "Broken", AssignedToID: &assignee}},
		createErr: errors.New("insert failed"),
	}
	processOverdueTasks(context.Background(), repo)
	if !strings.Contains(logs.String(), constants.LogNotificationFailure) || !strings.Contains(logs.String(), "task_id=9") {
		t.Fatalf("expected notification failure log, got %q", logs.String())
	}
}

func TestProcessOverdueTasksStopsOnCanceledContext(t *testing.T) {
	assignee := uint(1)
	repo := &stubOverdueRepo{
		tasks: []models.Task{{ID: 1, Title: "Should Not Run", AssignedToID: &assignee}},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	processOverdueTasks(ctx, repo)

	if len(repo.notifications) != 0 {
		t.Fatalf("expected 0 notifications on canceled context, got %d", len(repo.notifications))
	}
}

func TestStartOverdueWorkerRunsTicksAndStopsCleanly(t *testing.T) {
	logs := captureWorkerLogs(t)
	assignee := uint(4)
	repo := &stubOverdueRepo{
		tasks:  []models.Task{{ID: 7, Title: "Overdue Item", AssignedToID: &assignee}},
		listCh: make(chan struct{}, 10),
	}

	ctx, cancel := context.WithCancel(context.Background())
	StartOverdueWorker(ctx, repo, 5*time.Millisecond)

	for i := 0; i < 2; i++ {
		select {
		case <-repo.listCh:
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for worker run %d", i+1)
		}
	}
	cancel()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(logs.String(), constants.LogOverdueWorkerStop) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	out := logs.String()
	if !strings.Contains(out, constants.LogOverdueWorkerStart) {
		t.Fatalf("expected start log, got %q", out)
	}
	if !strings.Contains(out, constants.LogOverdueWorkerStop) {
		t.Fatalf("expected stop log, got %q", out)
	}
}
