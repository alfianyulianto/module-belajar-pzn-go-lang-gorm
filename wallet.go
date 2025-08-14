package main

import "time"

type Wallet struct {
	ID        int64     `gorm:"primary_key;column:id;autoIncrement"`
	UserId    string    `gorm:"column:user_id"`
	Balance   int64     `gorm:"column:balance"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`

	//INFO: untuk menamnahkan relation Belongs To di One to Many
	//INFO: karena Golang tidak bisa cyclic maka kita perlu menambahkan pointer
	User *User `gorm:"foreignKey:user_id;references:id"`
}

func (w *Wallet) TableName() string {
	return "wallets"
}
