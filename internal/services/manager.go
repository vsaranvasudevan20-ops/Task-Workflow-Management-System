package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
)

// ManagerUseCase is the project-management application contract.
type ManagerUseCase interface {
	CreateProject(context.Context, *models.Project) error
	UpdateProject(context.Context, uint, uint, models.Project) (models.Project, error)
	DeleteProject(context.Context, uint, uint) error
	CreateTask(context.Context, uint, uint, *models.Task) (models.Task, error)
	UpdateTask(context.Context, uint, uint, models.Task) (models.Task, error)
	DeleteTask(context.Context, uint, uint) error
	AssignTask(context.Context, uint, uint, uint) (models.Task, error)
	AssignTasks(context.Context, uint, []uint, uint) []AssignmentResult
	AddProjectMember(context.Context, uint, uint, uint, string) error
	RemoveProjectMember(context.Context, uint, uint, uint) error
	ListProjects(context.Context) ([]models.Project, error)
	GetProject(context.Context, uint) (models.Project, error)
	ListTasks(context.Context, string, string, string, string, int, int) ([]models.Task, int64, error)
	GetTask(context.Context, uint) (models.Task, error)
	ListComments(context.Context, uint, uint) ([]models.TaskComment, error)
}

// ManagerService owns manager-specific project and task use cases.
type ManagerService struct {
	users    UserExistenceRepository
	projects ProjectRepository
	tasks    ManagerTaskRepository
	queries  QueryRepository
	audit    AuditWriter
}

func NewManagerServiceWithRepositories(users UserExistenceRepository, projects ProjectRepository, tasks ManagerTaskRepository, queries QueryRepository, audit AuditWriter) *ManagerService {
	return &ManagerService{users: users, projects: projects, tasks: tasks, queries: queries, audit: audit}
}

func (s *ManagerService) requireProjectManager(ctx context.Context, projectID, actorID uint) error {
	allowed, err := s.tasks.IsProjectManager(ctx, projectID, actorID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (s *ManagerService) CreateProject(ctx context.Context, project *models.Project) error {
	log.Printf("%s service=manager method=CreateProject actor_id=%d", constants.LogServiceOperation, project.CreatedByID)
	project.Name = strings.TrimSpace(project.Name)
	if err := requiredString(constants.FieldName, project.Name); err != nil {
		return logServiceError("manager", "CreateProject", err)
	}
	if err := requiredUint(constants.FieldCreatedByID, project.CreatedByID); err != nil {
		return logServiceError("manager", "CreateProject", err)
	}
	exists, err := s.users.ExistsUser(ctx, project.CreatedByID)
	if err != nil {
		return logServiceError("manager", "CreateProject", err)
	}
	if !exists {
		return logServiceError("manager", "CreateProject", fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorProjectCreatorNotFound))
	}
	if project.Status == "" {
		project.Status = constants.ProjectStatusActive
	}
	if !oneOf(project.Status, constants.ProjectStatusActive, constants.ProjectStatusCompleted, constants.ProjectStatusArchived) {
		return logServiceError("manager", "CreateProject", fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidProjectStatus))
	}
	if project.StartDate != nil && project.EndDate != nil && project.EndDate.Before(*project.StartDate) {
		return logServiceError("manager", "CreateProject", fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorEndDateBeforeStartDate))
	}
	if err := s.projects.CreateProject(ctx, project); err != nil {
		return logServiceError("manager", "CreateProject", err)
	}
	log.Printf("%s project_id=%d actor_id=%d", constants.LogProjectCreated, project.ID, project.CreatedByID)
	return nil
}

func (s *ManagerService) UpdateProject(ctx context.Context, actorID, id uint, project models.Project) (models.Project, error) {
	log.Printf("%s service=manager method=UpdateProject project_id=%d actor_id=%d", constants.LogServiceOperation, id, actorID)
	if err := s.requireProjectManager(ctx, id, actorID); err != nil {
		return logServiceResult("manager", "UpdateProject", models.Project{}, err)
	}
	project.Name = strings.TrimSpace(project.Name)
	if err := requiredString(constants.FieldName, project.Name); err != nil {
		return logServiceResult("manager", "UpdateProject", models.Project{}, err)
	}
	if !oneOf(project.Status, constants.ProjectStatusActive, constants.ProjectStatusCompleted, constants.ProjectStatusArchived) {
		return logServiceResult("manager", "UpdateProject", models.Project{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidProjectStatus))
	}
	if project.StartDate != nil && project.EndDate != nil && project.EndDate.Before(*project.StartDate) {
		return logServiceResult("manager", "UpdateProject", models.Project{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorEndDateBeforeStartDate))
	}
	updated, err := s.projects.UpdateProject(ctx, id, map[string]any{
		constants.FieldName: project.Name, constants.FieldDescription: project.Description,
		constants.FieldStartDate: project.StartDate, constants.FieldEndDate: project.EndDate,
		constants.FieldStatus: project.Status,
	})
	if err == nil {
		log.Printf("%s project_id=%d", constants.LogProjectUpdated, id)
	}
	return logServiceResult("manager", "UpdateProject", updated, err)
}

func (s *ManagerService) DeleteProject(ctx context.Context, actorID, id uint) error {
	log.Printf("%s service=manager method=DeleteProject project_id=%d actor_id=%d", constants.LogServiceOperation, id, actorID)
	if err := s.requireProjectManager(ctx, id, actorID); err != nil {
		return logServiceError("manager", "DeleteProject", err)
	}
	if err := s.projects.DeleteProject(ctx, id); err != nil {
		return logServiceError("manager", "DeleteProject", err)
	}
	log.Printf("%s project_id=%d", constants.LogProjectDeleted, id)
	return nil
}

func (s *ManagerService) CreateTask(ctx context.Context, actorID, projectID uint, task *models.Task) (models.Task, error) {
	log.Printf("%s service=manager method=CreateTask project_id=%d actor_id=%d", constants.LogServiceOperation, projectID, actorID)
	if s.tasks == nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, fmt.Errorf("%s", constants.ErrorTaskRepositoryUnavailable))
	}
	if err := s.requireProjectManager(ctx, projectID, actorID); err != nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, err)
	}
	project, err := s.queries.GetProject(ctx, projectID)
	if err != nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, err)
	}
	task.Title = strings.TrimSpace(task.Title)
	if err := requiredString(constants.FieldTitle, task.Title); err != nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, err)
	}
	if task.Priority == "" {
		task.Priority = constants.TaskPriorityMedium
	}
	if !oneOf(task.Priority, constants.TaskPriorityLow, constants.TaskPriorityMedium, constants.TaskPriorityHigh) {
		return logServiceResult("manager", "CreateTask", models.Task{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidPriority))
	}
	if task.Status == "" {
		task.Status = constants.TaskStatusTodo
	}
	if !oneOf(task.Status, constants.TaskStatusTodo, constants.TaskStatusInProgress, constants.TaskStatusReview, constants.TaskStatusCompleted) {
		return logServiceResult("manager", "CreateTask", models.Task{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidTaskStatus))
	}
	if task.AssignedToID != nil {
		member, err := s.tasks.IsProjectMember(ctx, projectID, *task.AssignedToID)
		if err != nil {
			return logServiceResult("manager", "CreateTask", models.Task{}, err)
		}
		if !member {
			return logServiceResult("manager", "CreateTask", models.Task{}, fmt.Errorf("%w: %s", ErrForbidden, constants.ErrorAssigneeNotMember))
		}
	}
	task.ProjectID = project.ID
	task.CreatedByID = actorID
	if err := s.tasks.CreateTask(ctx, task); err != nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditTaskCreated, EntityType: constants.EntityTask, EntityID: task.ID, UpdatedValue: models.AuditDetails{constants.FieldTitle: task.Title, constants.FieldProjectID: task.ProjectID, constants.FieldStatus: task.Status}}); err != nil {
		return logServiceResult("manager", "CreateTask", models.Task{}, err)
	}
	log.Printf("%s task_id=%d project_id=%d actor_id=%d", constants.LogTaskCreated, task.ID, projectID, actorID)
	created, err := s.queries.GetTask(ctx, task.ID)
	return logServiceResult("manager", "CreateTask", created, err)
}

func (s *ManagerService) UpdateTask(ctx context.Context, actorID, taskID uint, input models.Task) (models.Task, error) {
	log.Printf("%s service=manager method=UpdateTask task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	current, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("manager", "UpdateTask", models.Task{}, err)
	}
	if err := s.requireProjectManager(ctx, current.ProjectID, actorID); err != nil {
		return logServiceResult("manager", "UpdateTask", models.Task{}, err)
	}
	updated, err := s.updateTask(ctx, actorID, taskID, current, input)
	return logServiceResult("manager", "UpdateTask", updated, err)
}

func (s *ManagerService) DeleteTask(ctx context.Context, actorID, taskID uint) error {
	log.Printf("%s service=manager method=DeleteTask task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	current, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceError("manager", "DeleteTask", err)
	}
	if err := s.requireProjectManager(ctx, current.ProjectID, actorID); err != nil {
		return logServiceError("manager", "DeleteTask", err)
	}
	if err := s.tasks.DeleteTask(ctx, taskID); err != nil {
		return logServiceError("manager", "DeleteTask", err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditTaskDeleted, EntityType: constants.EntityTask, EntityID: taskID, PreviousValue: models.AuditDetails{constants.FieldTitle: current.Title}}); err != nil {
		return logServiceError("manager", "DeleteTask", err)
	}
	log.Printf("%s task_id=%d actor_id=%d", constants.LogTaskDeleted, taskID, actorID)
	return nil
}

func (s *ManagerService) AssignTask(ctx context.Context, actorID, taskID, assigneeID uint) (models.Task, error) {
	log.Printf("%s service=manager method=AssignTask task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	task, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("manager", "AssignTask", models.Task{}, err)
	}
	if err := s.requireProjectManager(ctx, task.ProjectID, actorID); err != nil {
		return logServiceResult("manager", "AssignTask", models.Task{}, err)
	}
	member, err := s.tasks.IsProjectMember(ctx, task.ProjectID, assigneeID)
	if err != nil {
		return logServiceResult("manager", "AssignTask", models.Task{}, err)
	}
	if !member {
		return logServiceResult("manager", "AssignTask", models.Task{}, ErrForbidden)
	}
	assigned, err := s.tasks.AssignTaskTransactional(ctx, taskID, assigneeID, actorID)
	if err == nil {
		log.Printf("%s task_id=%d assignee_id=%d actor_id=%d", constants.LogTaskAssigned, taskID, assigneeID, actorID)
	}
	return logServiceResult("manager", "AssignTask", assigned, err)
}

func (s *ManagerService) AssignTasks(ctx context.Context, actorID uint, taskIDs []uint, assigneeID uint) []AssignmentResult {
	log.Printf("%s service=manager method=AssignTasks task_count=%d actor_id=%d", constants.LogServiceOperation, len(taskIDs), actorID)
	results := make([]AssignmentResult, len(taskIDs))
	var wg sync.WaitGroup
	for i, taskID := range taskIDs {
		wg.Add(1)
		go func(index int, id uint) {
			defer wg.Done()
			if ctx.Err() != nil {
				results[index] = AssignmentResult{TaskID: id, Error: ctx.Err().Error()}
				return
			}
			_, err := s.AssignTask(ctx, actorID, id, assigneeID)
			results[index] = AssignmentResult{TaskID: id, Success: err == nil}
			if err != nil {
				results[index].Error = err.Error()
				log.Printf("%s task_id=%d actor_id=%d error=%v", constants.LogTaskAssignmentFailure, id, actorID, err)
			}
		}(i, taskID)
	}
	wg.Wait()
	return results
}

func (s *ManagerService) AddProjectMember(ctx context.Context, actorID, projectID, userID uint, role string) error {
	log.Printf("%s service=manager method=AddProjectMember project_id=%d user_id=%d actor_id=%d", constants.LogServiceOperation, projectID, userID, actorID)
	if err := s.requireProjectManager(ctx, projectID, actorID); err != nil {
		return logServiceError("manager", "AddProjectMember", err)
	}
	exists, err := s.users.ExistsUser(ctx, userID)
	if err != nil {
		return logServiceError("manager", "AddProjectMember", err)
	}
	if !exists {
		return logServiceError("manager", "AddProjectMember", fmt.Errorf("%w: %s", ErrNotFound, constants.ErrorUserNotFound))
	}
	role = strings.TrimSpace(role)
	if role == "" {
		role = constants.RoleEmployee
	}
	if !oneOf(role, constants.RoleManager, constants.RoleEmployee) {
		return logServiceError("manager", "AddProjectMember", fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidRole))
	}
	if err := s.tasks.AddProjectMember(ctx, projectID, userID, role); err != nil {
		return logServiceError("manager", "AddProjectMember", err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditProjectMemberAdded, EntityType: constants.EntityProject, EntityID: projectID, UpdatedValue: models.AuditDetails{constants.FieldUserID: userID, constants.FieldRoleParam: role}}); err != nil {
		return logServiceError("manager", "AddProjectMember", err)
	}
	log.Printf("%s project_id=%d user_id=%d actor_id=%d", constants.LogProjectMemberAdded, projectID, userID, actorID)
	return nil
}

func (s *ManagerService) RemoveProjectMember(ctx context.Context, actorID, projectID, userID uint) error {
	log.Printf("%s service=manager method=RemoveProjectMember project_id=%d user_id=%d actor_id=%d", constants.LogServiceOperation, projectID, userID, actorID)
	if err := s.requireProjectManager(ctx, projectID, actorID); err != nil {
		return logServiceError("manager", "RemoveProjectMember", err)
	}
	if err := s.tasks.RemoveProjectMember(ctx, projectID, userID); err != nil {
		return logServiceError("manager", "RemoveProjectMember", err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditProjectMemberRemoved, EntityType: constants.EntityProject, EntityID: projectID, PreviousValue: models.AuditDetails{constants.FieldUserID: userID}}); err != nil {
		return logServiceError("manager", "RemoveProjectMember", err)
	}
	log.Printf("%s project_id=%d user_id=%d actor_id=%d", constants.LogProjectMemberRemoved, projectID, userID, actorID)
	return nil
}

func (s *ManagerService) ListProjects(ctx context.Context) ([]models.Project, error) {
	log.Printf("%s service=manager method=ListProjects", constants.LogServiceOperation)
	projects, err := s.queries.ListProjects(ctx)
	return logServiceResult("manager", "ListProjects", projects, err)
}

func (s *ManagerService) GetProject(ctx context.Context, id uint) (models.Project, error) {
	log.Printf("%s service=manager method=GetProject project_id=%d", constants.LogServiceOperation, id)
	project, err := s.queries.GetProject(ctx, id)
	return logServiceResult("manager", "GetProject", project, err)
}

func (s *ManagerService) ListTasks(ctx context.Context, status, priority, search, sortBy string, page, pageSize int) ([]models.Task, int64, error) {
	log.Printf("%s service=manager method=ListTasks", constants.LogServiceOperation)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = constants.PageSizeFallback
	}
	tasks, total, err := s.queries.ListTasks(ctx, nil, nil, status, priority, search, sortBy, page, pageSize)
	return tasks, total, logServiceError("manager", "ListTasks", err)
}

func (s *ManagerService) GetTask(ctx context.Context, id uint) (models.Task, error) {
	log.Printf("%s service=manager method=GetTask task_id=%d", constants.LogServiceOperation, id)
	task, err := s.queries.GetTask(ctx, id)
	return logServiceResult("manager", "GetTask", task, err)
}

func (s *ManagerService) ListComments(ctx context.Context, actorID, taskID uint) ([]models.TaskComment, error) {
	log.Printf("%s service=manager method=ListComments task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	task, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("manager", "ListComments", []models.TaskComment(nil), err)
	}
	member, err := s.tasks.IsProjectMember(ctx, task.ProjectID, actorID)
	if err != nil {
		return logServiceResult("manager", "ListComments", []models.TaskComment(nil), err)
	}
	if !member {
		return logServiceResult("manager", "ListComments", []models.TaskComment(nil), ErrForbidden)
	}
	comments, err := s.queries.ListComments(ctx, taskID)
	return logServiceResult("manager", "ListComments", comments, err)
}

func (s *ManagerService) updateTask(ctx context.Context, actorID, taskID uint, current models.Task, input models.Task) (models.Task, error) {
	updates := map[string]any{}
	previous := models.AuditDetails{}
	updated := models.AuditDetails{}
	if input.Title != "" {
		trimmedTitle := strings.TrimSpace(input.Title)
		if trimmedTitle == "" {
			return models.Task{}, fmt.Errorf("%w: %s", ErrRequiredField, fmt.Sprintf(constants.ErrorFieldRequiredFormat, constants.FieldTitle))
		}
		updates[constants.FieldTitle] = trimmedTitle
		previous[constants.FieldTitle] = current.Title
		updated[constants.FieldTitle] = trimmedTitle
	}
	if input.Description != "" {
		updates[constants.FieldDescription] = input.Description
		previous[constants.FieldDescription] = current.Description
		updated[constants.FieldDescription] = input.Description
	}
	if input.Priority != "" {
		if !oneOf(input.Priority, constants.TaskPriorityLow, constants.TaskPriorityMedium, constants.TaskPriorityHigh) {
			return models.Task{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidPriority)
		}
		updates[constants.FieldPriority] = input.Priority
		previous[constants.FieldPriority] = current.Priority
		updated[constants.FieldPriority] = input.Priority
	}
	if input.Status != "" {
		if !oneOf(input.Status, constants.TaskStatusTodo, constants.TaskStatusInProgress, constants.TaskStatusReview, constants.TaskStatusCompleted) {
			return models.Task{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidTaskStatus)
		}
		updates[constants.FieldStatus] = input.Status
		previous[constants.FieldStatus] = current.Status
		updated[constants.FieldStatus] = input.Status
	}
	if input.AssignedToID != nil {
		member, err := s.tasks.IsProjectMember(ctx, current.ProjectID, *input.AssignedToID)
		if err != nil {
			return models.Task{}, err
		}
		if !member {
			return models.Task{}, ErrForbidden
		}
		updates[constants.FieldAssignedToID] = *input.AssignedToID
		previous[constants.FieldAssignedToID] = current.AssignedToID
		updated[constants.FieldAssignedToID] = *input.AssignedToID
	}
	if input.DueDate != nil {
		updates[constants.FieldDueDate] = input.DueDate
		previous[constants.FieldDueDate] = current.DueDate
		updated[constants.FieldDueDate] = input.DueDate
	}
	if len(updates) == 0 {
		return current, nil
	}
	updatedTask, err := s.tasks.UpdateTask(ctx, taskID, updates)
	if err != nil {
		return models.Task{}, err
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditTaskUpdated, EntityType: constants.EntityTask, EntityID: taskID, PreviousValue: previous, UpdatedValue: updated}); err != nil {
		return models.Task{}, err
	}
	log.Printf("%s task_id=%d actor_id=%d", constants.LogTaskUpdated, taskID, actorID)
	return updatedTask, nil
}
