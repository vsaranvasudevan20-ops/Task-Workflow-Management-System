package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"taskmanager/internal/config"
	"taskmanager/internal/constants"
	"taskmanager/internal/middleware"
	"taskmanager/internal/models"
	"taskmanager/internal/repositories"
	"taskmanager/internal/routes"
	"taskmanager/internal/services"
	"taskmanager/internal/workers"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("%s: %v", constants.LogConfigLoadFailure, err)
	}
	gin.SetMode(cfg.GinMode)
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("%s: %v", constants.LogDatabaseConnectFail, err)
	}
	log.Printf("%s", constants.LogDatabaseConnected)
	if err := db.AutoMigrate(&models.User{}, &models.Project{}, &models.ProjectMember{}, &models.Task{}, &models.TaskComment{}, &models.AuditLog{}, &models.Notification{}); err != nil {
		log.Fatalf("%s: %v", constants.LogDatabaseMigrateFail, err)
	}
	log.Printf("%s", constants.LogDatabaseMigrated)
	server := buildServer(cfg, db)
	go func() {
		log.Printf("%s address=:%s url=http://localhost:%s", constants.LogServerStart, cfg.Port, cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("%s: %v", constants.LogServerFailure, err)
		}
	}()
	workerContext, cancelWorkers := context.WithCancel(context.Background())
	workers.StartOverdueWorker(workerContext, &repositories.Repository{DB: db}, time.Minute)
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	<-stop.Done()
	cancelWorkers()
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdown); err != nil {
		log.Printf("%s: %v", constants.LogServerShutdownFail, err)
	} else {
		log.Printf("%s", constants.LogServerShutdown)
	}
	if sqlDB, err := db.DB(); err != nil {
		log.Printf("%s: %v", constants.LogDatabaseHandleFail, err)
	} else if err := sqlDB.Close(); err != nil {
		log.Printf("%s: %v", constants.LogDatabaseCloseFail, err)
	} else {
		log.Printf("%s", constants.LogDatabaseClosed)
	}
}

func parseDurationOrZero(raw string) time.Duration {
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0
	}
	return value
}

func buildServer(cfg config.Config, db *gorm.DB) *http.Server {
	baseRepository := &repositories.Repository{DB: db}
	adminRepository := &repositories.AdminRepository{DB: db}
	managerRepository := &repositories.ManagerRepository{DB: db}
	employeeRepository := &repositories.EmployeeRepository{DB: db}

	jwtAuth := middleware.NewJWTAuthWithTTL(
		cfg.JWTSecret,
		parseDurationOrZero(cfg.JWTAccessTTL),
		parseDurationOrZero(cfg.JWTRefreshTTL),
	)

	sharedService := services.New(baseRepository, jwtAuth)
	adminService := services.NewAdminServiceWithRepositories(adminRepository, baseRepository, adminRepository)
	managerService := services.NewManagerServiceWithRepositories(baseRepository, managerRepository, managerRepository, baseRepository, baseRepository)
	employeeService := services.NewEmployeeServiceWithRepositories(baseRepository, employeeRepository, baseRepository)

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.New(sharedService, adminService, managerService, employeeService, jwtAuth),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
