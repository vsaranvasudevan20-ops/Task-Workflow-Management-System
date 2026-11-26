package handlers

import (
	"net/http"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

// ManagerHandler exposes project and task handlers available to managers.
type ManagerHandler struct {
	*Handler
	ManagerService services.ManagerUseCase
}

func (h *ManagerHandler) CreateProject(c *gin.Context) {
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerProjectInput
	if !bind(c, &input) {
		return
	}
	project := models.Project{Name: input.Name, Description: input.Description, StartDate: input.StartDate, EndDate: input.EndDate, Status: input.Status, CreatedByID: claims.UserID}
	if err := h.ManagerService.CreateProject(c.Request.Context(), &project); err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": project})
}

func (h *ManagerHandler) UpdateProject(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerProjectInput
	if !bind(c, &input) {
		return
	}
	value, err := h.ManagerService.UpdateProject(c.Request.Context(), claims.UserID, id, models.Project{Name: input.Name, Description: input.Description, StartDate: input.StartDate, EndDate: input.EndDate, Status: input.Status})
	respond(c, value, err)
}

func (h *ManagerHandler) DeleteProject(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	if err := h.ManagerService.DeleteProject(c.Request.Context(), claims.UserID, id); err != nil {
		respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ManagerHandler) CreateTask(c *gin.Context) {
	projectID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerTaskInput
	if !bind(c, &input) {
		return
	}
	value, err := h.ManagerService.CreateTask(c.Request.Context(), claims.UserID, projectID, &models.Task{Title: input.Title, Description: input.Description, AssignedToID: input.AssignedToID, Priority: input.Priority, Status: input.Status, DueDate: input.DueDate})
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": value})
}

func (h *ManagerHandler) UpdateTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerTaskInput
	if !bind(c, &input) {
		return
	}
	value, err := h.ManagerService.UpdateTask(c.Request.Context(), claims.UserID, id, models.Task{Title: input.Title, Description: input.Description, AssignedToID: input.AssignedToID, Priority: input.Priority, Status: input.Status, DueDate: input.DueDate})
	respond(c, value, err)
}

func (h *ManagerHandler) DeleteTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	if err := h.ManagerService.DeleteTask(c.Request.Context(), claims.UserID, id); err != nil {
		respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ManagerHandler) AssignTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input struct {
		AssigneeID uint `json:"assignee_id"`
	}
	if !bind(c, &input) {
		return
	}
	value, err := h.ManagerService.AssignTask(c.Request.Context(), claims.UserID, id, input.AssigneeID)
	respond(c, value, err)
}

func (h *ManagerHandler) AssignTasks(c *gin.Context) {
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerAssignmentInput
	if !bind(c, &input) {
		return
	}
	values := h.ManagerService.AssignTasks(c.Request.Context(), claims.UserID, input.TaskIDs, input.AssigneeID)
	c.JSON(http.StatusMultiStatus, gin.H{"data": values})
}

func (h *ManagerHandler) AddProjectMember(c *gin.Context) {
	projectID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.ManagerMemberInput
	if !bind(c, &input) {
		return
	}
	err := h.ManagerService.AddProjectMember(c.Request.Context(), claims.UserID, projectID, input.UserID, input.Role)
	respond(c, gin.H{constants.FieldProjectID: projectID, constants.FieldUserID: input.UserID}, err)
}

func (h *ManagerHandler) RemoveProjectMember(c *gin.Context) {
	projectID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	userID, ok := pathID(c, constants.FieldUserID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	if err := h.ManagerService.RemoveProjectMember(c.Request.Context(), claims.UserID, projectID, userID); err != nil {
		respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ManagerHandler) ListProjects(c *gin.Context) {
	values, err := h.ManagerService.ListProjects(c.Request.Context())
	respond(c, values, err)
}

func (h *ManagerHandler) GetProject(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.ManagerService.GetProject(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *ManagerHandler) ListTasks(c *gin.Context) {
	page, pageSize := normalizePagination(c)
	values, total, err := h.ManagerService.ListTasks(c.Request.Context(), c.Query(constants.FieldStatus), c.Query(constants.FieldPriority), c.Query(constants.FieldSearch), c.Query(constants.FieldSort), page, pageSize)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": values, "pagination": gin.H{constants.FieldPage: page, constants.FieldPageSize: pageSize, "total": total}})
}

func (h *ManagerHandler) GetTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.ManagerService.GetTask(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *ManagerHandler) ListComments(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	values, err := h.ManagerService.ListComments(c.Request.Context(), claims.UserID, id)
	respond(c, values, err)
}
