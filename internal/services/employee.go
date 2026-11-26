package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
)

// EmployeeUseCase is the employee-facing application contract.
type EmployeeUseCase interface {
	ListAssignedTasks(context.Context, uint, string, string, string, string, int, int) ([]models.Task, int64, error)
	UpdateAssignedTask(context.Context, uint, uint, models.Task) (models.Task, error)
	AddComment(context.Context, uint, uint, string) (models.TaskComment, error)
	ListComments(context.Context, uint, uint) ([]models.TaskComment, error)
	ListProjects(context.Context) ([]models.Project, error)
	GetProject(context.Context, uint) (models.Project, error)
	GetTask(context.Context, uint, uint) (models.Task, error)
}

// EmployeeService owns employee assigned-task and comment use cases.
type EmployeeService struct {
	queries QueryRepository
	tasks   EmployeeTaskRepository
	audit   AuditWriter
}

func NewEmployeeServiceWithRepositories(queries QueryRepository, tasks EmployeeTaskRepository, audit AuditWriter) *EmployeeService {
	return &EmployeeService{queries: queries, tasks: tasks, audit: audit}
}

func (s *EmployeeService) ListAssignedTasks(ctx context.Context, actorID uint, status, priority, search, sortBy string, page, pageSize int) ([]models.Task, int64, error) {
	log.Printf("%s service=employee method=ListAssignedTasks actor_id=%d", constants.LogServiceOperation, actorID)
	if s.tasks == nil || s.queries == nil {
		return nil, 0, logServiceError("employee", "ListAssignedTasks", fmt.Errorf("%s", constants.ErrorTaskRepositoryUnavailable))
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = constants.PageSizeFallback
	}
	assigneeID := &actorID
	tasks, total, err := s.queries.ListTasks(ctx, nil, assigneeID, status, priority, search, sortBy, page, pageSize)
	return tasks, total, logServiceError("employee", "ListAssignedTasks", err)
}

func (s *EmployeeService) UpdateAssignedTask(ctx context.Context, actorID, taskID uint, input models.Task) (models.Task, error) {
	log.Printf("%s service=employee method=UpdateAssignedTask task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	current, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, err)
	}
	member, err := s.tasks.IsProjectMember(ctx, current.ProjectID, actorID)
	if err != nil {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, err)
	}
	if !member || current.AssignedToID == nil || *current.AssignedToID != actorID {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, ErrForbidden)
	}
	input.Status = strings.TrimSpace(input.Status)
	if input.Status == "" {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, fmt.Errorf("%w: %s", ErrRequiredField, constants.ErrorStatusRequired))
	}
	if !oneOf(input.Status, constants.EmployeeTaskStatusTodo, constants.EmployeeTaskStatusInProgress, constants.EmployeeTaskStatusReview, constants.EmployeeTaskStatusCompleted) {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, fmt.Errorf("%w: %s", ErrInvalid, constants.ErrorInvalidTaskStatus))
	}
	updatedTask, err := s.tasks.UpdateTask(ctx, taskID, map[string]any{constants.FieldStatus: input.Status})
	if err != nil {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditTaskUpdated, EntityType: constants.EntityTask, EntityID: taskID, PreviousValue: models.AuditDetails{constants.FieldStatus: current.Status}, UpdatedValue: models.AuditDetails{constants.FieldStatus: input.Status}}); err != nil {
		return logServiceResult("employee", "UpdateAssignedTask", models.Task{}, err)
	}
	log.Printf("%s task_id=%d actor_id=%d", constants.LogTaskUpdated, taskID, actorID)
	return updatedTask, nil
}

func (s *EmployeeService) AddComment(ctx context.Context, actorID, taskID uint, body string) (models.TaskComment, error) {
	log.Printf("%s service=employee method=AddComment task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	body = strings.TrimSpace(body)
	if err := requiredString(constants.FieldBody, body); err != nil {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, err)
	}
	task, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, err)
	}
	member, err := s.tasks.IsProjectMember(ctx, task.ProjectID, actorID)
	if err != nil {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, err)
	}
	if !member {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, ErrForbidden)
	}
	comment := models.TaskComment{TaskID: taskID, UserID: actorID, Body: body}
	if err := s.tasks.AddComment(ctx, &comment); err != nil {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, err)
	}
	if err := s.audit.CreateAuditLog(ctx, &models.AuditLog{ActorID: actorID, Action: constants.AuditTaskCommentAdded, EntityType: constants.EntityTask, EntityID: taskID}); err != nil {
		return logServiceResult("employee", "AddComment", models.TaskComment{}, err)
	}
	log.Printf("%s task_id=%d comment_id=%d actor_id=%d", constants.LogTaskCommentAdded, taskID, comment.ID, actorID)
	return comment, nil
}

func (s *EmployeeService) ListComments(ctx context.Context, actorID, taskID uint) ([]models.TaskComment, error) {
	log.Printf("%s service=employee method=ListComments task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	task, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("employee", "ListComments", []models.TaskComment(nil), err)
	}
	member, err := s.tasks.IsProjectMember(ctx, task.ProjectID, actorID)
	if err != nil {
		return logServiceResult("employee", "ListComments", []models.TaskComment(nil), err)
	}
	if !member {
		return logServiceResult("employee", "ListComments", []models.TaskComment(nil), ErrForbidden)
	}
	comments, err := s.queries.ListComments(ctx, taskID)
	return logServiceResult("employee", "ListComments", comments, err)
}

func (s *EmployeeService) ListProjects(ctx context.Context) ([]models.Project, error) {
	log.Printf("%s service=employee method=ListProjects", constants.LogServiceOperation)
	projects, err := s.queries.ListProjects(ctx)
	return logServiceResult("employee", "ListProjects", projects, err)
}

func (s *EmployeeService) GetProject(ctx context.Context, id uint) (models.Project, error) {
	log.Printf("%s service=employee method=GetProject project_id=%d", constants.LogServiceOperation, id)
	project, err := s.queries.GetProject(ctx, id)
	return logServiceResult("employee", "GetProject", project, err)
}

func (s *EmployeeService) GetTask(ctx context.Context, actorID, taskID uint) (models.Task, error) {
	log.Printf("%s service=employee method=GetTask task_id=%d actor_id=%d", constants.LogServiceOperation, taskID, actorID)
	task, err := s.queries.GetTask(ctx, taskID)
	if err != nil {
		return logServiceResult("employee", "GetTask", models.Task{}, err)
	}
	member, err := s.tasks.IsProjectMember(ctx, task.ProjectID, actorID)
	if err != nil {
		return logServiceResult("employee", "GetTask", models.Task{}, err)
	}
	if !member || task.AssignedToID == nil || *task.AssignedToID != actorID {
		return logServiceResult("employee", "GetTask", models.Task{}, ErrForbidden)
	}
	return task, nil
}
