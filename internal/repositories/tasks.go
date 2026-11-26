package repositories

import (
	"context"

	"taskmanager/internal/models"

	"gorm.io/gorm"
)

func (r *Repository) ListTasks(ctx context.Context, projectID *uint, assigneeID *uint, status, priority, search string, sortBy string, page, pageSize int) ([]models.Task, int64, error) {
	return listTasks(ctx, r.DB, projectID, assigneeID, status, priority, search, sortBy, page, pageSize)
}

func listTasks(ctx context.Context, db *gorm.DB, projectID *uint, assigneeID *uint, status, priority, search string, sortBy string, page, pageSize int) ([]models.Task, int64, error) {
	query := db.WithContext(ctx).Model(&models.Task{}).Preload("Project").Preload("AssignedTo")
	if projectID != nil {
		query = query.Where("project_id = ?", *projectID)
	}
	if assigneeID != nil {
		query = query.Where("assigned_to_id = ?", *assigneeID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}
	if search != "" {
		query = query.Where("title ILIKE ?", "%"+search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, logRepositoryError("ListTasks.Count", err)
	}

	switch sortBy {
	case "due_date":
		query = query.Order("due_date ASC NULLS LAST")
	case "-due_date":
		query = query.Order("due_date DESC")
	case "-created_at":
		query = query.Order("created_at DESC")
	default:
		query = query.Order("created_at ASC")
	}

	var tasks []models.Task
	offset := (page - 1) * pageSize
	err := query.Limit(pageSize).Offset(offset).Find(&tasks).Error
	if err != nil {
		return nil, 0, logRepositoryError("ListTasks", err)
	}
	return tasks, total, nil
}

func updateTaskWithPreloads(ctx context.Context, db *gorm.DB, id uint, updates map[string]any) (models.Task, error) {
	var task models.Task
	if err := db.WithContext(ctx).First(&task, id).Error; err != nil {
		return task, err
	}
	if err := db.WithContext(ctx).Model(&task).Updates(updates).Error; err != nil {
		return task, err
	}
	err := db.WithContext(ctx).Preload("Project").Preload("AssignedTo").Preload("CreatedBy").First(&task, id).Error
	return task, err
}
