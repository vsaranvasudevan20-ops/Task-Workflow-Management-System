package handlers

import (
	"net/http"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

// EmployeeHandler exposes handlers available to employees.
type EmployeeHandler struct {
	*Handler
	EmployeeService services.EmployeeUseCase
}

func (h *EmployeeHandler) UpdateAssignedTask(c *gin.Context) {
	taskID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.EmployeeTaskUpdateInput
	if !bind(c, &input) {
		return
	}
	value, err := h.EmployeeService.UpdateAssignedTask(c.Request.Context(), claims.UserID, taskID, models.Task{Status: input.Status})
	respond(c, value, err)
}

func (h *EmployeeHandler) AddComment(c *gin.Context) {
	taskID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	var input models.EmployeeCommentInput
	if !bind(c, &input) {
		return
	}
	value, err := h.EmployeeService.AddComment(c.Request.Context(), claims.UserID, taskID, input.Body)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": value})
}

func (h *EmployeeHandler) ListAssignedTasks(c *gin.Context) {
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	page, pageSize := normalizePagination(c)
	values, total, err := h.EmployeeService.ListAssignedTasks(c.Request.Context(), claims.UserID, c.Query(constants.FieldStatus), c.Query(constants.FieldPriority), c.Query(constants.FieldSearch), c.Query(constants.FieldSort), page, pageSize)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": values, "pagination": gin.H{constants.FieldPage: page, constants.FieldPageSize: pageSize, "total": total}})
}

func (h *EmployeeHandler) ListComments(c *gin.Context) {
	taskID, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	values, err := h.EmployeeService.ListComments(c.Request.Context(), claims.UserID, taskID)
	respond(c, values, err)
}

func (h *EmployeeHandler) ListProjects(c *gin.Context) {
	values, err := h.EmployeeService.ListProjects(c.Request.Context())
	respond(c, values, err)
}

func (h *EmployeeHandler) GetProject(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.EmployeeService.GetProject(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *EmployeeHandler) GetTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	value, err := h.EmployeeService.GetTask(c.Request.Context(), claims.UserID, id)
	respond(c, value, err)
}
