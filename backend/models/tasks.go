package models

import "time"

type Task struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title" binding:"required,min=3"`
	Description string    `gorm:"type:text" json:"description"`
	Status      string    `gorm:"type:varchar(50);default:'pending';index" json:"status" binding:"required,oneof=pending in_progress completed"`
	Priority    string    `gorm:"type:varchar(50);default:'medium';index" json:"priority" binding:"required,oneof=low medium high"`
	DueDate     time.Time `gorm:"not null" json:"due_date" binding:"required"`
	UserID      uint      `gorm:"not null;index" json:"user_id"` // Binds task to a user
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
