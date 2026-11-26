package models

import "time"

// Manager is the project-manager-specific view of a user account.
type Manager User

func (Manager) TableName() string { return "users" }

type ManagerProjectInput struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Status      string     `json:"status"`
	CreatedByID uint       `json:"created_by_id"`
}

type ManagerAssignmentInput struct {
	TaskIDs    []uint `json:"task_ids"`
	AssigneeID uint   `json:"assignee_id"`
}

type ManagerTaskInput struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	AssignedToID *uint      `json:"assigned_to_id"`
	Priority     string     `json:"priority"`
	Status       string     `json:"status"`
	DueDate      *time.Time `json:"due_date"`
}

type ManagerMemberInput struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
}

type Project struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Name        string     `json:"name" gorm:"not null;size:160"`
	Description string     `json:"description" gorm:"type:text;not null;default:''"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Status      string     `json:"status" gorm:"not null;default:active;size:30;check:status IN ('active','completed','archived')"`
	CreatedByID uint       `json:"created_by_id" gorm:"not null;index"`
	CreatedBy   User       `json:"-" gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ProjectMember struct {
	ProjectID uint      `json:"project_id" gorm:"primaryKey;autoIncrement:false"`
	Project   Project   `json:"-" gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	UserID    uint      `json:"user_id" gorm:"primaryKey;autoIncrement:false"`
	User      User      `json:"-" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Role      string    `json:"role" gorm:"not null;size:20;check:role IN ('manager','employee')"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	Title        string     `json:"title" gorm:"not null;size:160"`
	Description  string     `json:"description" gorm:"type:text;not null;default:''"`
	ProjectID    uint       `json:"project_id" gorm:"not null;index"`
	Project      Project    `json:"project,omitempty" gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	AssignedToID *uint      `json:"assigned_to_id" gorm:"index"`
	AssignedTo   *User      `json:"assigned_to,omitempty" gorm:"foreignKey:AssignedToID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Priority     string     `json:"priority" gorm:"not null;default:medium;size:20;check:priority IN ('low','medium','high')"`
	Status       string     `json:"status" gorm:"not null;default:todo;size:20;check:status IN ('todo','in_progress','review','completed')"`
	DueDate      *time.Time `json:"due_date"`
	CreatedByID  uint       `json:"created_by_id" gorm:"not null;index"`
	CreatedBy    User       `json:"-" gorm:"foreignKey:CreatedByID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
