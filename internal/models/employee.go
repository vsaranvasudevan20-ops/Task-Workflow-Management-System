package models

import "time"

// Employee is the employee-specific view of a user account.
type Employee User

func (Employee) TableName() string { return "users" }

type EmployeeTaskUpdateInput struct {
	Status string `json:"status"`
}

type EmployeeCommentInput struct {
	Body string `json:"body"`
}

type TaskComment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	TaskID    uint      `json:"task_id" gorm:"not null;index"`
	Task      Task      `json:"-" gorm:"foreignKey:TaskID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	User      User      `json:"user" gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Body      string    `json:"body" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
}
