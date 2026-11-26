package handlers

import (
	"net/http"
	"strconv"

	"taskmanager/internal/constants"
	"taskmanager/internal/models"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

// AdminHandler exposes the handlers available to administrators.
type AdminHandler struct {
	*Handler
	AdminService services.AdminUseCase
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var input models.AdminCreateUserInput
	if !bind(c, &input) {
		return
	}
	value, err := h.AdminService.CreateUser(c.Request.Context(), input.Name, input.Email, input.Password, input.Role)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": value})
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	var input models.AdminCreateUserInput
	if !bind(c, &input) {
		return
	}
	value, err := h.AdminService.UpdateUser(c.Request.Context(), id, optional(input.Name), optional(input.Email), optional(input.Role), input.Active)
	respond(c, value, err)
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	if err := h.AdminService.DeleteUser(c.Request.Context(), id); err != nil {
		respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AdminHandler) ListAuditLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery(constants.FieldLimit, constants.DefaultAuditLimit))
	values, err := h.AdminService.ListAuditLogs(c.Request.Context(), limit)
	respond(c, values, err)
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	values, err := h.AdminService.ListUsers(c.Request.Context())
	respond(c, values, err)
}

func (h *AdminHandler) GetUser(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.AdminService.GetUser(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *AdminHandler) ListUsersByRole(c *gin.Context) {
	role := c.Param(constants.FieldRoleParam)
	values, err := h.AdminService.ListUsersByRole(c.Request.Context(), role)
	respond(c, values, err)
}

func (h *AdminHandler) ListProjects(c *gin.Context) {
	values, err := h.AdminService.ListProjects(c.Request.Context())
	respond(c, values, err)
}

func (h *AdminHandler) GetProject(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.AdminService.GetProject(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *AdminHandler) ListTasks(c *gin.Context) {
	page, pageSize := normalizePagination(c)
	values, total, err := h.AdminService.ListTasks(c.Request.Context(), c.Query(constants.FieldStatus), c.Query(constants.FieldPriority), c.Query(constants.FieldSearch), c.Query(constants.FieldSort), page, pageSize)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": values, "pagination": gin.H{constants.FieldPage: page, constants.FieldPageSize: pageSize, "total": total}})
}

func (h *AdminHandler) GetTask(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	value, err := h.AdminService.GetTask(c.Request.Context(), id)
	respond(c, value, err)
}

func (h *AdminHandler) ListComments(c *gin.Context) {
	id, ok := pathID(c, constants.FieldID)
	if !ok {
		return
	}
	values, err := h.AdminService.ListComments(c.Request.Context(), id)
	respond(c, values, err)
}
