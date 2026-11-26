package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	Service services.SharedUseCase
}

type authInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": gin.H{constants.FieldStatus: constants.HealthStatusOK}})
}

func (h *Handler) Register(c *gin.Context) {
	var input authInput
	if !bind(c, &input) {
		return
	}
	value, err := h.Service.Register(c.Request.Context(), input.Name, input.Email, input.Password, input.Role)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": value})
}

func (h *Handler) Login(c *gin.Context) {
	var input authInput
	if !bind(c, &input) {
		return
	}
	value, err := h.Service.Login(c.Request.Context(), input.Email, input.Password)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": value})
}

func (h *Handler) RefreshToken(c *gin.Context) {
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !bind(c, &input) {
		return
	}
	value, err := h.Service.RefreshToken(c.Request.Context(), input.RefreshToken)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": value})
}

func (h *Handler) Profile(c *gin.Context) {
	claims, ok := currentUser(c)
	if !ok {
		return
	}
	value, err := h.Service.Profile(c.Request.Context(), claims.UserID)
	if err != nil {
		respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": value})
}

func (h *Handler) ListRoles(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": h.Service.Roles()})
}

func bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		log.Printf("%s method=%s url=%s error=%v", constants.LogRequestBodyFailure, c.Request.Method, middleware.RequestURL(c.Request), err)
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": constants.ErrorInvalidRequestBody}})
		return false
	}
	return true
}

func pathID(c *gin.Context, key string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(key), 10, 32)
	if err != nil || value == 0 {
		log.Printf("%s url=%s parameter=%s", constants.LogPathParameterFailure, middleware.RequestURL(c.Request), key)
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"message": constants.ErrorInvalidResourceID}})
		return 0, false
	}
	return uint(value), true
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func currentUser(c *gin.Context) (middleware.Claims, bool) {
	claims, ok := middleware.CurrentUser(c)
	if !ok {
		respond(c, nil, services.ErrUnauthorized)
		return middleware.Claims{}, false
	}
	return claims, true
}

func normalizePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery(constants.FieldPage, constants.DefaultPage))
	pageSize, _ := strconv.Atoi(c.DefaultQuery(constants.FieldPageSize, constants.DefaultPageSize))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = constants.PageSizeFallback
	}
	return page, pageSize
}

func respond(c *gin.Context, value any, err error) {
	if err != nil {
		status, message := http.StatusInternalServerError, constants.ErrorInternalServer
		switch {
		case errors.Is(err, services.ErrRequiredField), errors.Is(err, services.ErrInvalid):
			status, message = http.StatusBadRequest, err.Error()
		case errors.Is(err, services.ErrUnauthorized):
			status, message = http.StatusUnauthorized, err.Error()
		case errors.Is(err, services.ErrForbidden):
			status, message = http.StatusForbidden, err.Error()
		case errors.Is(err, services.ErrNotFound), errors.Is(err, gorm.ErrRecordNotFound):
			status, message = http.StatusNotFound, constants.ErrorResourceNotFound
		case errors.Is(err, services.ErrConflict):
			status, message = http.StatusConflict, err.Error()
		case errors.Is(err, gorm.ErrDuplicatedKey):
			status, message = http.StatusConflict, constants.ErrorResourceAlreadyExists
		}
		log.Printf("%s method=%s url=%s status=%d error=%v", constants.LogRequestFailure, c.Request.Method, middleware.RequestURL(c.Request), status, err)
		c.JSON(status, gin.H{"error": gin.H{"message": message}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": value})
}
