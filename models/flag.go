package models

import (
	"time"

	"gorm.io/gorm"
)

type Flag struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	Key               string         `gorm:"uniqueIndex;not null" json:"key"` // e.g., "new-login-ui"
	Name              string         `json:"name"`                            // e.g., "New Login UI"
	Description       string         `json:"description"`
	Enabled           bool           `gorm:"default:false" json:"enabled"`
	RolloutPercentage int            `gorm:"default:0" json:"rollout_percentage"` // 0-100
	Rules             string         `gorm:"type:jsonb" json:"rules"`             // JSON rules for targeting
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}
