package main

import "gorm.io/gorm"

type Todo struct {
	//INFO: sebenarnya GORM sudah menyediakan struct Model yang berisis ID, CreatedAt, UpdatedAt, dan Delete
	gorm.Model

	UserId      string `gorm:"column:user_id"`
	Title       string `gorm:"column:title"`
	Description string `gorm:"column:description"`

	//ID        int64     `gorm:"primary_key;column:id;autoIncrement"`
	//CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	//UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	//
	////INFO: gorm.DeletedAt merupakan alias dari sql.NullTime
	//DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}
