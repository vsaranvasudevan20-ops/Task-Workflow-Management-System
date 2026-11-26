package repositories

import (
	"context"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"

	"gorm.io/gorm/clause"
)

func (r *Repository) CreateNotification(ctx context.Context, notification *models.Notification) error {
	err := r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "task_id"}, {Name: "type"}},
		DoNothing: true,
	}).Create(notification).Error
	return logRepositoryError("CreateNotification", err)
}

func (r *Repository) ListOverdueTasks(ctx context.Context) ([]models.Task, error) {
	var tasks []models.Task
	err := r.DB.WithContext(ctx).
		Where("due_date IS NOT NULL AND due_date < NOW() AND status <> ?", constants.TaskStatusCompleted).
		Find(&tasks).Error
	return logRepositoryResult("ListOverdueTasks", tasks, err)
}
