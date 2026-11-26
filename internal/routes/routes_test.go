package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

type routeAdminStub struct {
	services.AdminUseCase
	projectsCalled bool
}

func (s *routeAdminStub) ListProjects(context.Context) ([]models.Project, error) {
	s.projectsCalled = true
	return []models.Project{}, nil
}

type routeManagerStub struct {
	services.ManagerUseCase
	projectsCalled bool
}

func (s *routeManagerStub) ListProjects(context.Context) ([]models.Project, error) {
	s.projectsCalled = true
	return []models.Project{}, nil
}

type routeEmployeeStub struct {
	services.EmployeeUseCase
	projectsCalled bool
}

func (s *routeEmployeeStub) ListProjects(context.Context) ([]models.Project, error) {
	s.projectsCalled = true
	return []models.Project{}, nil
}

func TestNewRouterBuildsWithoutDuplicateRoutePanicAndDispatchesByRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtAuth := middleware.NewJWTAuth("test-secret")
	adminSvc := &routeAdminStub{}
	managerSvc := &routeManagerStub{}
	employeeSvc := &routeEmployeeStub{}

	engine := New(nil, adminSvc, managerSvc, employeeSvc, jwtAuth)

	adminToken, _, err := jwtAuth.GenerateAccessToken(1, constants.RoleAdmin, "a@example.com")
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}
	managerToken, _, err := jwtAuth.GenerateAccessToken(2, constants.RoleManager, "m@example.com")
	if err != nil {
		t.Fatalf("failed to generate manager token: %v", err)
	}
	employeeToken, _, err := jwtAuth.GenerateAccessToken(3, constants.RoleEmployee, "e@example.com")
	if err != nil {
		t.Fatalf("failed to generate employee token: %v", err)
	}

	for _, tc := range []struct {
		name   string
		token  string
		called *bool
	}{
		{"admin", adminToken, &adminSvc.projectsCalled},
		{"manager", managerToken, &managerSvc.projectsCalled},
		{"employee", employeeToken, &employeeSvc.projectsCalled},
	} {
		req := httptest.NewRequest(http.MethodGet, constants.RouteAPIBase+constants.RouteProjects, nil)
		req.Header.Set(constants.HeaderAuthorization, constants.BearerScheme+" "+tc.token)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d (body=%s)", tc.name, rec.Code, rec.Body.String())
		}
		if !*tc.called {
			t.Fatalf("%s: expected role-specific service to be called", tc.name)
		}
	}
}
