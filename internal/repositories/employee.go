package repositories

import (
	"context"

	"taskmanager/internal/models"

	"gorm.io/gorm"
)

// EmployeeRepository exposes employee-specific persistence operations.
type EmployeeRepository struct {
	DB *gorm.DB
}

// AddComment adds a comment to a task.
func (r *EmployeeRepository) AddComment(ctx context.Context, comment *models.TaskComment) error {
	return logRepositoryError("Employee.AddComment", r.DB.WithContext(ctx).Create(comment).Error)
}

func (r *EmployeeRepository) UpdateTask(ctx context.Context, id uint, updates map[string]any) (models.Task, error) {
	task, err := updateTaskWithPreloads(ctx, r.DB, id, updates)
	return logRepositoryResult("Employee.UpdateTask", task, err)
}

func (r *EmployeeRepository) IsProjectMember(ctx context.Context, projectID, userID uint) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&models.ProjectMember{}).Where("project_id = ? AND user_id = ?", projectID, userID).Count(&count).Error
	return logRepositoryResult("Employee.IsProjectMember", count > 0, err)
}
