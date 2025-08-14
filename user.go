package main

import "time"

// INFO: GORM melakukan mapping secara otomatis, jadi nama table akan dipilih dari nama sturct tapi lower_case dan jamak
// INFO: disini struct menggunkaan nama User maka table yang digunakan adalah table users
// User => users
// OrderDetail => order_details
// Order => orders

type Name struct {
	FirstName  string `gorm:"column:first_name"`
	MiddleName string `gorm:"column:middle_name"`
	LastName   string `gorm:"column:last_name"`
}

type User struct {
	//INFO: sebanarnya ketika kita membuat sebuah struct yang ada field ID, maka secara otomatis akan dijadikan primary key
	//ID        string

	ID string `gorm:"primary_key;column:id"`

	//INFO: sebenarnya kita tidak perlu melakukann convention untuk nama tiap field di struct karena sudah sesuai dengan nama kolom di table
	//INFO: secara default nama kolom di table itu snack_case tapi untuk nama field di struct SnakeCase
	Password string `gorm:"column:password"`

	//INFO: Embedded Struct
	//Name string `gorm:"column:name"`
	Name Name `gorm:"embedded"`

	//INFO: sebarnya ini sudah sesuai dengan convetion,karena nama field sudah sesuai CreatedAt dan UpdataedAt
	//INFO: CreatedAt dan UpdatedAt akan di ubah menggunkan time.Now() ketika create Model
	//INFO: UpdatedAt akan diubah menggunakan time.Now() ketike update Model
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`

	//INFO: Field Permission ignore untuk read dan write
	Information string `gorm:"-"`

	// INFO: untuk menambahkan relation One to One
	Wallet Wallet `gorm:"foreignKey:user_id;references:id"`

	//INFO: untuk menamnahkan relation One to Many
	Addresses []Address `gorm:"foreignKey:user_id;references:id"`

	//INFO: untuk menamnahkan relation Many to Many
	LikeProducts []Product `gorm:"many2many:user_like_product;foreignKey:id;joinReferences:user_id;references:id;referenceForeignKey:product_id"`
}

// INFO: ini digunakan untuk merubah nama table name nya
func (u *User) TableName() string {
	//INFO: walaupun nama table untuk struct User adalah table users
	//INFO: ini cuma menunjukan aja kalo ada cara merubah table name nya
	//INFO: disini tidak bisa melakukan logika lain selain return, misal ingin merubah-ubah nama tablenya ini tidak bisa karena ini hanya dipanggil sekali
	return "users"
}
