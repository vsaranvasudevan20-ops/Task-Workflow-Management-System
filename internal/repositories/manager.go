package repositories

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"
)

// ManagerRepository exposes manager-specific persistence operations.
type ManagerRepository struct {
	DB *gorm.DB
}

func (r *ManagerRepository) CreateProject(ctx context.Context, project *models.Project) error {
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(project).Error; err != nil {
			return err
		}
		member := models.ProjectMember{
			ProjectID: project.ID,
			UserID:    project.CreatedByID,
			Role:      constants.RoleManager,
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: constants.FieldProjectID}, {Name: constants.FieldUserID}},
			DoUpdates: clause.Assignments(map[string]any{constants.FieldRoleParam: constants.RoleManager}),
		}).Create(&member).Error
	})
	return logRepositoryError("Manager.CreateProject", err)
}

func (r *ManagerRepository) UpdateProject(ctx context.Context, id uint, updates map[string]any) (models.Project, error) {
	var project models.Project
	if err := r.DB.WithContext(ctx).First(&project, id).Error; err != nil {
		return project, logRepositoryError("Manager.UpdateProject", err)
	}
	if err := r.DB.WithContext(ctx).Model(&project).Updates(updates).Error; err != nil {
		return project, logRepositoryError("Manager.UpdateProject", err)
	}
	if err := r.DB.WithContext(ctx).First(&project, id).Error; err != nil {
		return project, logRepositoryError("Manager.UpdateProject", err)
	}
	return logRepositoryResult("Manager.UpdateProject", project, nil)
}

func (r *ManagerRepository) DeleteProject(ctx context.Context, id uint) error {
	res := r.DB.WithContext(ctx).Delete(&models.Project{}, id)
	if res.Error != nil {
		return logRepositoryError("Manager.DeleteProject", res.Error)
	}
	if res.RowsAffected == 0 {
		return logRepositoryError("Manager.DeleteProject", gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *ManagerRepository) IsProjectManager(ctx context.Context, projectID, userID uint) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&models.ProjectMember{}).
		Where("project_id = ? AND user_id = ? AND role = ?", projectID, userID, constants.RoleManager).
		Count(&count).Error
	return logRepositoryResult("Manager.IsProjectManager", count > 0, err)
}

func (r *ManagerRepository) CreateTask(ctx context.Context, task *models.Task) error {
	return logRepositoryError("Manager.CreateTask", r.DB.WithContext(ctx).Create(task).Error)
}

func (r *ManagerRepository) UpdateTask(ctx context.Context, id uint, updates map[string]any) (models.Task, error) {
	task, err := updateTaskWithPreloads(ctx, r.DB, id, updates)
	return logRepositoryResult("Manager.UpdateTask", task, err)
}

func (r *ManagerRepository) DeleteTask(ctx context.Context, id uint) error {
	res := r.DB.WithContext(ctx).Delete(&models.Task{}, id)
	if res.Error != nil {
		return logRepositoryError("Manager.DeleteTask", res.Error)
	}
	if res.RowsAffected == 0 {
		return logRepositoryError("Manager.DeleteTask", gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *ManagerRepository) IsProjectMember(ctx context.Context, projectID, userID uint) (bool, error) {
	var count int64
	err := r.DB.WithContext(ctx).Model(&models.ProjectMember{}).Where("project_id = ? AND user_id = ?", projectID, userID).Count(&count).Error
	return logRepositoryResult("Manager.IsProjectMember", count > 0, err)
}

func (r *ManagerRepository) AddProjectMember(ctx context.Context, projectID, userID uint, role string) error {
	member := models.ProjectMember{ProjectID: projectID, UserID: userID, Role: strings.TrimSpace(role)}
	err := r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: constants.FieldProjectID}, {Name: constants.FieldUserID}},
		DoUpdates: clause.Assignments(map[string]any{constants.FieldRoleParam: member.Role}),
	}).Create(&member).Error
	return logRepositoryError("Manager.AddProjectMember", err)
}

func (r *ManagerRepository) RemoveProjectMember(ctx context.Context, projectID, userID uint) error {
	res := r.DB.WithContext(ctx).Where("project_id = ? AND user_id = ?", projectID, userID).Delete(&models.ProjectMember{})
	if res.Error != nil {
		return logRepositoryError("Manager.RemoveProjectMember", res.Error)
	}
	if res.RowsAffected == 0 {
		return logRepositoryError("Manager.RemoveProjectMember", gorm.ErrRecordNotFound)
	}
	return nil
}

func (r *ManagerRepository) AssignTaskTransactional(ctx context.Context, taskID, assigneeID, actorID uint) (models.Task, error) {
	var task models.Task
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return err
		}
		previous := task.AssignedToID
		if err := tx.Model(&task).Update(constants.FieldAssignedToID, assigneeID).Error; err != nil {
			return err
		}
		audit := models.AuditLog{
			ActorID:       actorID,
			Action:        constants.AuditTaskAssigned,
			EntityType:    constants.EntityTask,
			EntityID:      taskID,
			PreviousValue: models.AuditDetails{constants.FieldAssignedToID: previous},
			UpdatedValue:  models.AuditDetails{constants.FieldAssignedToID: assigneeID},
			IPAddress:     middleware.ClientIPFromContext(ctx),
		}
		if err := tx.Create(&audit).Error; err != nil {
			return err
		}
		return tx.Preload("AssignedTo").Preload("Project").First(&task, taskID).Error
	})
	return logRepositoryResult("Manager.AssignTaskTransactional", task, err)
}
