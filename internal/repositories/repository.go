package repositories

import (
	"context"
	"log"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User
	err := r.DB.WithContext(ctx).Where("email = ?", email).First(&user).Error
	return logRepositoryResult("GetUserByEmail", user, err)
}

func (r *Repository) UpdateUser(ctx context.Context, id uint, updates map[string]any) (models.User, error) {
	user, err := Update[models.User](ctx, r.DB, id, updates)
	return logRepositoryResult("UpdateUser", user, err)
}

func (r *Repository) CreateAuditLog(ctx context.Context, entry *models.AuditLog) error {
	if entry != nil && entry.IPAddress == "" {
		entry.IPAddress = middleware.ClientIPFromContext(ctx)
	}
	return logRepositoryError("CreateAuditLog", r.DB.WithContext(ctx).Create(entry).Error)
}

func (r *Repository) CreateUser(ctx context.Context, user *models.User) error {
	return logRepositoryError("CreateUser", r.DB.WithContext(ctx).Create(user).Error)
}

func (r *Repository) GetUser(ctx context.Context, id uint) (models.User, error) {
	var user models.User
	err := r.DB.WithContext(ctx).First(&user, id).Error
	return logRepositoryResult("GetUser", user, err)
}

func (r *Repository) ExistsUser(ctx context.Context, id uint) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Count(&count).Error
	return logRepositoryResult("ExistsUser", count > 0, err)
}

func (r *Repository) ListProjects(ctx context.Context) ([]models.Project, error) {
	var projects []models.Project
	err := r.DB.WithContext(ctx).Order("id").Find(&projects).Error
	return logRepositoryResult("ListProjects", projects, err)
}

func (r *Repository) GetProject(ctx context.Context, id uint) (models.Project, error) {
	var project models.Project
	err := r.DB.WithContext(ctx).First(&project, id).Error
	return logRepositoryResult("GetProject", project, err)
}

func (r *Repository) ListComments(ctx context.Context, taskID uint) ([]models.TaskComment, error) {
	var comments []models.TaskComment
	err := r.DB.WithContext(ctx).Preload("User").Where("task_id = ?", taskID).Order("created_at ASC").Find(&comments).Error
	return logRepositoryResult("ListComments", comments, err)
}

func (r *Repository) GetTask(ctx context.Context, id uint) (models.Task, error) {
	var task models.Task
	err := r.DB.WithContext(ctx).Preload("Project").Preload("AssignedTo").Preload("CreatedBy").First(&task, id).Error
	return logRepositoryResult("GetTask", task, err)
}

func logRepositoryError(operation string, err error) error {
	if err != nil {
		log.Printf("%s operation=%s error=%v", constants.LogRepositoryFailure, operation, err)
	}
	return err
}

func logRepositoryResult[T any](operation string, result T, err error) (T, error) {
	if err != nil {
		log.Printf("%s operation=%s error=%v", constants.LogRepositoryFailure, operation, err)
	}
	return result, err
}

func Update[T any](ctx context.Context, db *gorm.DB, id uint, updates map[string]any) (T, error) {
	var value T
	if err := db.WithContext(ctx).First(&value, id).Error; err != nil {
		return value, err
	}
	if err := db.WithContext(ctx).Model(&value).Updates(updates).Error; err != nil {
		return value, err
	}
	if err := db.WithContext(ctx).First(&value, id).Error; err != nil {
		return value, err
	}
	return value, nil
}
