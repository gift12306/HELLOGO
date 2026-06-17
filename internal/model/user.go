package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户数据模型（数据库表映射）
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
	Name      string         `json:"name"`
	Age       int            `json:"age"`
	Password  string         `gorm:"not null" json:"-"` // json:"-" 保证返回JSON时忽略密码
}
