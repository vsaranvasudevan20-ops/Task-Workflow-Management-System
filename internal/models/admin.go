package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"taskmanager/internal/constants"
)

// Admin is the administrator-specific view of a user account.
type Admin User

func (Admin) TableName() string { return "users" }

type AuditDetails map[string]any

func (d AuditDetails) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil
	}
	value, err := json.Marshal(d)
	return string(value), err
}

func (d *AuditDetails) Scan(value any) error {
	if value == nil {
		*d = nil
		return nil
	}
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return errors.New(constants.ErrorAuditDetailsMustBeJSON)
	}
	return json.Unmarshal(data, d)
}

type User struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	Name             string    `json:"name" gorm:"not null;size:120"`
	Email            string    `json:"email" gorm:"not null;uniqueIndex;size:255"`
	PasswordHash     string    `json:"-" gorm:"not null;default:''"`
	Role             string    `json:"role" gorm:"not null;default:employee;size:20;check:role IN ('admin','manager','employee')"`
	Active           bool      `json:"active" gorm:"not null;default:true"`
	RefreshTokenHash string    `json:"-" gorm:"size:255"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID            uint         `json:"id" gorm:"primaryKey"`
	ActorID       uint         `json:"actor_id" gorm:"index;not null"`
	Actor         User         `json:"-" gorm:"foreignKey:ActorID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Action        string       `json:"action" gorm:"size:100;not null"`
	EntityType    string       `json:"entity_type" gorm:"size:100;not null;index:idx_audit_entity"`
	EntityID      uint         `json:"entity_id" gorm:"index:idx_audit_entity"`
	PreviousValue AuditDetails `json:"previous_value,omitempty" gorm:"type:jsonb"`
	UpdatedValue  AuditDetails `json:"updated_value,omitempty" gorm:"type:jsonb"`
	IPAddress     string       `json:"ip_address,omitempty" gorm:"size:45"`
	CreatedAt     time.Time    `json:"created_at"`
}

type AdminCreateUserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Active   *bool  `json:"active"`
}

type AdminUpdateUserInput = AdminCreateUserInput
