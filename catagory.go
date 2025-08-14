package main

import (
	"database/sql"
	"time"
)

type Category struct {
	//INFO: <-:create hanya di create
	ID   string `gorm:"<-:create"`
	Name string

	//INFO: - artinya tidak perlu di create atau di update
	Information sql.NullString `gorm:"-"`

	//INFO: <-:create hanya di create
	CreatedAt time.Time `gorm:"<-:create"`

	//INFO: <- artinya di create dan diupdate
	UpdatedAt time.Time `gorm:"<-"`
}
