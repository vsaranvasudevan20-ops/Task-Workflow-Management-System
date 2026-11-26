package workers

import (
	"context"
	"log"
	"time"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
)

type OverdueRepository interface {
	ListOverdueTasks(context.Context) ([]models.Task, error)
	CreateNotification(context.Context, *models.Notification) error
}

func StartOverdueWorker(ctx context.Context, repo OverdueRepository, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		log.Printf("%s interval=%s", constants.LogOverdueWorkerStart, interval)

		processOverdueTasks(ctx, repo)
		for {
			select {
			case <-ctx.Done():
				log.Printf("%s", constants.LogOverdueWorkerStop)
				return
			case <-ticker.C:
				processOverdueTasks(ctx, repo)
			}
		}
	}()
}

func processOverdueTasks(ctx context.Context, repo OverdueRepository) {
	if repo == nil {
		log.Printf("%s: %s", constants.LogOverdueQueryFailure, constants.ErrorTaskRepositoryUnavailable)
		return
	}
	tasks, err := repo.ListOverdueTasks(ctx)
	if err != nil {
		log.Printf("%s: %v", constants.LogOverdueQueryFailure, err)
		return
	}

	for _, task := range tasks {
		if ctx.Err() != nil {
			return
		}
		if task.AssignedToID == nil {
			continue
		}

		notification := &models.Notification{
			UserID:  *task.AssignedToID,
			TaskID:  task.ID,
			Type:    constants.NotificationTypeOverdue,
			Message: "Task is overdue: " + task.Title,
		}
		if err := repo.CreateNotification(ctx, notification); err != nil {
			log.Printf("%s task_id=%d: %v", constants.LogNotificationFailure, task.ID, err)
		}
	}
}
