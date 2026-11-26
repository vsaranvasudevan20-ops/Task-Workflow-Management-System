package repositories

import (
	"context"

	"taskmanager/internal/models"

	"gorm.io/gorm"
)

// AdminRepository owns administrator user and audit persistence.
type AdminRepository struct {
	DB *gorm.DB
}

// CreateUser creates a new user in the database.
func (r *AdminRepository) CreateUser(ctx context.Context, user *models.Admin) error {
	return logRepositoryError("Admin.CreateUser", r.DB.WithContext(ctx).Create(user).Error)
}

// ListUsers retrieves all users from the database.
func (r *AdminRepository) ListUsers(ctx context.Context) ([]models.Admin, error) {
	var users []models.Admin
	err := r.DB.WithContext(ctx).Order("id").Find(&users).Error
	return logRepositoryResult("Admin.ListUsers", users, err)
}

// GetUser retrieves a user by ID.
func (r *AdminRepository) GetUser(ctx context.Context, id uint) (models.Admin, error) {
	var user models.Admin
	err := r.DB.WithContext(ctx).First(&user, id).Error
	return logRepositoryResult("Admin.GetUser", user, err)
}

// ExistsUser checks if a user exists by ID.
func (r *AdminRepository) ExistsUser(ctx context.Context, id uint) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&models.Admin{}).Where("id = ?", id).Count(&count).Error
	return logRepositoryResult("Admin.ExistsUser", count > 0, err)
}

// ListUsersByRole retrieves users by their role.
func (r *AdminRepository) ListUsersByRole(ctx context.Context, role string) ([]models.Admin, error) {
	var users []models.Admin
	err := r.DB.WithContext(ctx).Where("role = ?", role).Order("id").Find(&users).Error
	return logRepositoryResult("Admin.ListUsersByRole", users, err)
}

// UpdateUser updates an existing user in the database.
func (r *AdminRepository) UpdateUser(ctx context.Context, id uint, updates map[string]any) (models.Admin, error) {
	var user models.Admin
	if err := r.DB.WithContext(ctx).First(&user, id).Error; err != nil {
		return user, logRepositoryError("Admin.UpdateUser", err)
	}
	if err := r.DB.WithContext(ctx).Model(&user).Updates(updates).Error; err != nil {
		return user, logRepositoryError("Admin.UpdateUser", err)
	}
	if err := r.DB.WithContext(ctx).First(&user, id).Error; err != nil {
		return user, logRepositoryError("Admin.UpdateUser", err)
	}
	return logRepositoryResult("Admin.UpdateUser", user, nil)
}

// ListAuditLogs retrieves a list of audit logs, limited by the specified number.
func (r *AdminRepository) ListAuditLogs(ctx context.Context, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.DB.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logRepositoryResult("Admin.ListAuditLogs", logs, err)
}
