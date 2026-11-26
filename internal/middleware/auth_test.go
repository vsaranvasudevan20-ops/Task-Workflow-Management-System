package middleware

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskmanager/internal/constants"

	"github.com/gin-gonic/gin"
)

func captureMiddlewareLogs(t *testing.T) *bytes.Buffer {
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

func TestAuthMiddlewareLogsErrorDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := NewJWTAuth("test-secret")
	logs := captureMiddlewareLogs(t)

	router := gin.New()
	router.GET("/protected", auth.Middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
	var payload struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if payload.Error.Message != constants.ErrorMissingBearerToken {
		t.Fatalf("expected %q, got %q", constants.ErrorMissingBearerToken, payload.Error.Message)
	}
	logOutput := logs.String()
	if !strings.Contains(logOutput, constants.LogAuthenticationReject) || !strings.Contains(logOutput, constants.ErrorMissingBearerToken) || !strings.Contains(logOutput, "url=http://") {
		t.Fatalf("expected auth reject log with error message and HTTP URL, got %q", logOutput)
	}
}

func TestCurrentUserHandlesInvalidTypesSafely(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set(constants.ContextUserID, "not-a-uint")

	if _, ok := CurrentUser(c); ok {
		t.Fatal("expected CurrentUser to return false for invalid user_id type")
	}

	c.Set(constants.ContextUserID, uint(42))
	c.Set(constants.ContextUserRole, 123)
	claims, ok := CurrentUser(c)
	if !ok || claims.UserID != 42 || claims.Role != "" {
		t.Fatalf("unexpected claims result: %+v ok=%v", claims, ok)
	}
}
