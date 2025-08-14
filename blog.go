package main

import "time"

type Author struct {
	Name  string `gorm:"column:name"`
	Email string `gorm:"column:email"`
}

type Blog struct {
	ID string

	//INFO: ini merupakah embedded struct, digunakan untuk grouping kedalam sebuah struct
	Author Author `gorm:"embedded"`

	Upvotes   int32
	CreatedAt time.Time `gorm:"<-:create"`
	UpdatedAt time.Time `gorm:"<-"`
}
