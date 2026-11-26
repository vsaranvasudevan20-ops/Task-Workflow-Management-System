package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskmanager/internal/constants"
	"taskmanager/internal/services"

	"github.com/gin-gonic/gin"
)

type stubEmployeeService struct {
	services.EmployeeUseCase
}

type stubManagerService struct {
	services.ManagerUseCase
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prevWriter := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevWriter)
		log.SetFlags(prevFlags)
	})
	return &buf
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantMessage string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("expected status %d, got %d (body=%s)", wantStatus, rec.Code, rec.Body.String())
	}
	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode JSON error response: %v (body=%s)", err, rec.Body.String())
	}
	if payload.Error.Message != wantMessage {
		t.Fatalf("expected error message %q, got %q", wantMessage, payload.Error.Message)
	}
}

func TestManagerHandlersReturnUnauthorizedWithoutCurrentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &ManagerHandler{Handler: &Handler{}, ManagerService: &stubManagerService{}}

	cases := []struct {
		name   string
		method string
		path   string
		params gin.Params
		call   func(*gin.Context)
	}{
		{"CreateProject", http.MethodPost, "/projects", nil, handler.CreateProject},
		{"UpdateProject", http.MethodPut, "/projects/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.UpdateProject},
		{"DeleteProject", http.MethodDelete, "/projects/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.DeleteProject},
		{"CreateTask", http.MethodPost, "/projects/1/tasks", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.CreateTask},
		{"UpdateTask", http.MethodPut, "/tasks/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.UpdateTask},
		{"DeleteTask", http.MethodDelete, "/tasks/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.DeleteTask},
		{"AssignTask", http.MethodPost, "/tasks/1/assign", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.AssignTask},
		{"AssignTasks", http.MethodPost, "/tasks/assign/bulk", nil, handler.AssignTasks},
		{"AddProjectMember", http.MethodPost, "/projects/1/members", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.AddProjectMember},
		{"RemoveProjectMember", http.MethodDelete, "/projects/1/members/2", gin.Params{{Key: constants.FieldID, Value: "1"}, {Key: constants.FieldUserID, Value: "2"}}, handler.RemoveProjectMember},
		{"ListComments", http.MethodGet, "/tasks/1/comments", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.ListComments},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logs := captureLogs(t)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(tc.method, tc.path, nil)
			c.Params = tc.params

			tc.call(c)

			assertErrorResponse(t, rec, http.StatusUnauthorized, constants.ErrorUnauthorized)
			if !strings.Contains(logs.String(), constants.LogRequestFailure) {
				t.Fatalf("expected log to contain %q, got %q", constants.LogRequestFailure, logs.String())
			}
		})
	}
}

func TestEmployeeHandlersReturnUnauthorizedWithoutCurrentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := &EmployeeHandler{Handler: &Handler{}, EmployeeService: &stubEmployeeService{}}

	cases := []struct {
		name   string
		method string
		path   string
		params gin.Params
		call   func(*gin.Context)
	}{
		{"UpdateAssignedTask", http.MethodPut, "/tasks/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.UpdateAssignedTask},
		{"AddComment", http.MethodPost, "/tasks/1/comments", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.AddComment},
		{"ListAssignedTasks", http.MethodGet, "/tasks", nil, handler.ListAssignedTasks},
		{"ListComments", http.MethodGet, "/tasks/1/comments", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.ListComments},
		{"GetTask", http.MethodGet, "/tasks/1", gin.Params{{Key: constants.FieldID, Value: "1"}}, handler.GetTask},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logs := captureLogs(t)
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(tc.method, tc.path, nil)
			c.Params = tc.params

			tc.call(c)

			assertErrorResponse(t, rec, http.StatusUnauthorized, constants.ErrorUnauthorized)
			if !strings.Contains(logs.String(), constants.LogRequestFailure) {
				t.Fatalf("expected log to contain %q, got %q", constants.LogRequestFailure, logs.String())
			}
		})
	}
}

func TestRespondMapsConflictError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logs := captureLogs(t)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/test", nil)

	respond(c, nil, services.ErrConflict)

	assertErrorResponse(t, rec, http.StatusConflict, constants.ErrorResourceConflict)
	if !strings.Contains(logs.String(), constants.LogRequestFailure) {
		t.Fatalf("expected log to contain %q, got %q", constants.LogRequestFailure, logs.String())
	}
}
