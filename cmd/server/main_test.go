package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"taskmanager/internal/config"
	"taskmanager/internal/constants"

	"github.com/gin-gonic/gin"
)

func TestParseDurationOrZero(t *testing.T) {
	if got := parseDurationOrZero("15m"); got != 15*time.Minute {
		t.Fatalf("expected 15m, got %v", got)
	}
	if got := parseDurationOrZero("168h"); got != 168*time.Hour {
		t.Fatalf("expected 168h, got %v", got)
	}
	if got := parseDurationOrZero("not-a-duration"); got != 0 {
		t.Fatalf("expected 0 for invalid duration, got %v", got)
	}
	if got := parseDurationOrZero(""); got != 0 {
		t.Fatalf("expected 0 for empty duration, got %v", got)
	}
}

func TestBuildServerConfiguresAddressTimeoutAndRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{
		Port:          "9099",
		JWTSecret:     "test-secret",
		JWTAccessTTL:  "15m",
		JWTRefreshTTL: "invalid",
	}

	server := buildServer(cfg, nil)
	if server.Addr != ":9099" {
		t.Fatalf("expected Addr :9099, got %q", server.Addr)
	}
	if server.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("expected ReadHeaderTimeout 5s, got %v", server.ReadHeaderTimeout)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, constants.RouteHealth, nil)
	server.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from %s, got %d", constants.RouteHealth, rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, constants.RouteAPIBase+constants.RouteAuthMe, nil)
	server.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized on %s without token, got %d", constants.RouteAuthMe, rec.Code)
	}
}
