package main

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"strconv"
	"testing"
	"time"
)

// INFO: Database Connection
func OpenConnection() *gorm.DB {
	//file, _ := os.OpenFile("application.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	//writer := log.New(file, "\r\n", log.LstdFlags)

	dialector := mysql.Open("root:@tcp(127.0.0.1:3306)/belajar_golang_gorm?charset=utf8mb4&parseTime=True&loc=Local")
	db, err := gorm.Open(dialector, &gorm.Config{
		// INFO: untuk menambahkan sebuah logger
		Logger: logger.Default.LogMode(logger.Info),

		//INFO: untuk membuat logger file
		//Logger: logger.New(writer, logger.Config{
		//	LogLevel: logger.Info,
		//}),

		//	INFO: Performance
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		panic(err)
	}

	//INFO: Connetion Pool
	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	return db
}

var db = OpenConnection()

func TestOpenConnection(t *testing.T) {
	assert.NotNil(t, db)
}

// INFO: Raw SQL
func TestExecuteSQL(t *testing.T) {
	//INFO: karena Exec() balikannya sebuah struct pointer DB maka kita bisa mengambil Error nya
	err := db.Exec("INSERT INTO sample(id, name) VALUES (?, ?)", "1", "Alfian").Error
	assert.Nil(t, err)

	err = db.Exec("INSERT INTO sample(id, name) VALUES (?, ?)", "2", "Budi").Error
	assert.Nil(t, err)

	err = db.Exec("INSERT INTO sample(id, name) VALUES (?, ?)", "3", "Indah").Error
	assert.Nil(t, err)

	err = db.Exec("INSERT INTO sample(id, name) VALUES (?, ?)", "4", "Aji").Error
	assert.Nil(t, err)
}

type Sample struct {
	Id, Name string
}

func TestRawSQL(t *testing.T) {
	var sample Sample

	//INFO: karena Raw() balikannya sebuah struct pointer DB maka kita bisa mengambil Error nya
	//INFO: Scan() artinya kita langusn memasukan data nya ke dalam sebuah struct
	err := db.Raw("select id, name from  sample where id = ?", 1).Scan(&sample).Error
	fmt.Println(sample) // {1 Alfian}
	assert.Nil(t, err)
	assert.Equal(t, "Alfian", sample.Name)

	var samples []Sample
	err = db.Raw("select id, name from sample").Scan(&samples).Error
	fmt.Println(samples) // [{1 Alfian} {2 Budi} {3 Indah} {4 Aji}]
	assert.Nil(t, err)
	assert.Equal(t, "Budi", samples[1].Name)
	assert.Equal(t, 4, len(samples))

}

func TestSqlRow(t *testing.T) {
	var samples []Sample

	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name)
		assert.Nil(t, err)

		samples = append(samples, Sample{id, name})
	}
	fmt.Println(samples)

	assert.Equal(t, 4, len(samples))
}

func TestScanResult(t *testing.T) {
	var samples []Sample

	rows, err := db.Raw("select id, name from sample").Rows()
	assert.Nil(t, err)
	defer rows.Close()

	for rows.Next() {
		err = db.ScanRows(rows, &samples)
		assert.Nil(t, err)
	}
	fmt.Println(samples)
	assert.Equal(t, 4, len(samples))
}

// INFO: Create
func TestCreateUser(t *testing.T) {
	user := User{
		ID:       "1",
		Password: "rahasia",
		Name: Name{
			FirstName:  "Alfian",
			MiddleName: "Yulianto",
			LastName:   "Ganteng",
		},
		Information: "Ini akan di ignore",
	}

	//INFO: karena Create() balikannya sebuah struct DB maka kita bisa mengambil Error nya
	response := db.Create(&user)
	assert.Nil(t, response.Error)

	//INFO: RowsAffected untuk mendapatkan ada berapa banyak data yang berubah di database
	assert.Equal(t, 1, int(response.RowsAffected))
}

func TestBatchInsert(t *testing.T) {
	var users []User

	for i := 2; i < 10; i++ {
		user := User{
			ID: strconv.Itoa(i),
			Name: Name{
				FirstName:  "FirstName " + strconv.Itoa(i),
				MiddleName: "MiddleName " + strconv.Itoa(i),
				LastName:   "LastName " + strconv.Itoa(i),
			},
			Password: "rahasia",
		}

		users = append(users, user)
	}

	//INFO: karena Create() balikannya sebuah struct DB maka kita bisa mengambil Error nya
	response := db.Create(&users)
	assert.Nil(t, response.Error)

	assert.Equal(t, 8, int(response.RowsAffected))
}

// INFO: Trancation
func TestTranscationSuccess(t *testing.T) {
	var users []User
	db.Delete(&users, []int{10, 11})
	err := db.Transaction(func(tx *gorm.DB) error {
		//INFO: insert data ke 10
		err := tx.Create(&User{
			ID:       "10",
			Password: "rahasia",
			Name: Name{
				FirstName:  "FirstName 10",
				MiddleName: "MiddleName 10",
				LastName:   "LastName 10",
			},
		}).Error
		if err != nil {
			return err
		}

		//INFO: insert data ke 11
		err = tx.Create(&User{
			ID:       "11",
			Password: "rahasia",
			Name: Name{
				FirstName:  "FirstName 11",
				MiddleName: "MiddleName 11",
				LastName:   "LastName 11",
			},
		}).Error
		if err != nil {
			return err
		}

		return nil
	})
	assert.Nil(t, err)
}

func TestTransctionRollback(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		//INFO: insert data ke 12
		err := tx.Create(&User{
			ID:       "12",
			Password: "rahasia",
			Name: Name{
				FirstName:  "FirstName 12",
				MiddleName: "MiddleName 12",
				LastName:   "LastName 12",
			},
		}).Error
		if err != nil {
			return err
		}

		//INFO: insert data ke 13, tapi menggunakan ID yang sudah ada
		err = tx.Create(&User{
			ID:       "11",
			Password: "rahasia",
			Name: Name{
				FirstName:  "FirstName 13",
				MiddleName: "MiddleName 13",
				LastName:   "LastName 13",
			},
		}).Error
		if err != nil {
			return err
		}

		return nil
	})
	assert.NotNil(t, err)
}

func TestManualTransationSuccess(t *testing.T) {
	tx := db.Begin()
	defer tx.Rollback()

	//INFO: data ke 14
	err := tx.Create(&User{
		ID:       "14",
		Password: "rahasia",
		Name: Name{
			FirstName:  "FirstName 14",
			MiddleName: "MiddleName 14",
			LastName:   "LastName 14",
		},
	}).Error
	assert.Nil(t, err)

	//INFO: data ke 15
	err = tx.Create(&User{
		ID:       "15",
		Password: "rahasia",
		Name: Name{
			FirstName:  "FirstName 15",
			MiddleName: "MiddleName 15",
			LastName:   "LastName 15",
		},
	}).Error
	assert.Nil(t, err)
	if err == nil {
		tx.Commit()
	}
}

func TestManualTransactionRollbak(t *testing.T) {
	tx := db.Begin()
	defer tx.Rollback()

	//INFO: data ke 16
	err := tx.Create(&User{
		ID:       "16",
		Password: "rahasia",
		Name: Name{
			FirstName:  "FirstName 16",
			MiddleName: "MiddleName 16",
			LastName:   "LastName 16",
		},
	}).Error

	assert.Nil(t, err)

	//INFO: data ke 17 tapi menggunakan id yang sudah ada
	err = tx.Create(&User{
		ID:       "15",
		Password: "rahasia",
		Name: Name{
			FirstName:  "FirstName 17",
			MiddleName: "MiddleName 17",
			LastName:   "LastName 17",
		},
	}).Error
	assert.NotNil(t, err)

	if err == nil {
		tx.Commit()
	}
}

// INFO: Query
func TestQuerySingleObject(t *testing.T) {
	user := User{}
	//INFO: karena First() returnya sebuah struct DB maka kita bisa mengambil Error nya
	result := db.First(&user)
	fmt.Println(user)
	assert.Nil(t, result.Error)
	assert.Equal(t, "1", user.ID)

	user = User{}
	//INFO: karena First() returnya sebuah struct DB maka kita bisa mengambil Error nya
	result = db.Last(&user)
	fmt.Println(user)
	assert.Nil(t, result.Error)
	//INFO: data ID terkahit di database adalah 9 karena kita menggunakan varchar bukan integer ini membuat yang terkahir adalah 9
	assert.Equal(t, "9", user.ID)

}
func TestQuerySingleObjectInlineCondition(t *testing.T) {
	user := User{}
	//INFO: digunakan untuk mengambil data dengan id sama dengan 5
	err := db.First(&user, "id = ?", "5").Error
	fmt.Println(user)
	assert.Nil(t, err)
	assert.Equal(t, "5", user.ID)

	user = User{}
	//INFO: ketika menggunakan Take() tidak terdapat OrderBy, karena Take() tidak mengurutkan data
	err = db.Take(&user, "id = ?", 1).Error
	fmt.Println(user)
	assert.Nil(t, err)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, "Alfian", user.Name.FirstName)
}

func TestQueryAllObject(t *testing.T) {
	users := []User{}
	err := db.Find(&users, "id in ?", []string{"1", "2", "3", "4"}).Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))
}

// INFO: Query Condition
func TestQuryCondition(t *testing.T) {
	users := []User{}
	err := db.Where("password =?", "rahasia").
		Where("first_name like ?", "%FirstName 1%").
		Find(&users).
		Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))

}

func TestOrCondition(t *testing.T) {
	users := []User{}

	err := db.Where("password = ?", "rahasia").
		Where("first_name like ?", "%FirstName 1%").
		Or("first_name = ?", "Alfian").
		Find(&users).
		Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 5, len(users))
	assert.Equal(t, "Alfian", users[0].Name.FirstName)
}

func TestNotOperator(t *testing.T) {
	users := []User{}
	err := db.Not("first_name like ?", "%FirstName%").
		Where("password = ?", "rahasia").
		Find(&users).
		Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(users))
	assert.Equal(t, "Alfian", users[0].Name.FirstName)
}

func TestSelectFields(t *testing.T) {
	user := User{}
	err := db.Select("id", "first_name").First(&user).Error
	fmt.Println(user)
	assert.Nil(t, err)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, "Alfian", user.Name.FirstName)

	users := []User{}
	err = db.Select("id", "first_name").Find(&users).Error
	assert.Nil(t, err)

	for _, user := range users {
		fmt.Println(user)
		assert.NotNil(t, user.ID)
		assert.NotEqual(t, "", user.Name.FirstName)
	}

	assert.Equal(t, 13, len(users))
}

func TestStructCondition(t *testing.T) {
	//INFO: kita bisa menggunakan sebuah Struct dan Map untuk sebuah parameter di Where(), Not() dan Or()
	userCondition := User{
		Name: Name{
			FirstName: "FirstName 2",

			//INFO: jika kita menggunakan default value("", 0, false) dipencarian struct maka dianggap tidak menjadi sebuah kondisi
			LastName: "",
		},
		Password: "rahasia",
	}

	var users []User
	err := db.Where(userCondition).Find(&users).Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(users))
}

func TestMapCondition(t *testing.T) {
	//INFO: kita bisa menggunakan sebuah Struct dan Map untuk sebuah parameter di Where(), Not() dan Or()
	userCondition := map[string]interface{}{
		//INFO: berbeda dengan struct, kita bisa menggunakan default value di pencarian map
		"middle_name": "",
	}

	var users []User
	err := db.Where(userCondition).Find(&users).Error
	fmt.Println(users)
	assert.Nil(t, err)
	assert.Equal(t, 0, len(users))
}

func TestOrderLimitOffset(t *testing.T) {
	var users []User
	err := db.Order("id asc, first_name asc").Limit(5).Offset(5).Find(&users).Error
	for _, user := range users {
		fmt.Println(user)
	}
	assert.Nil(t, err)
}

// INFO: Query Non Model
type UserResponse struct {
	//INFO: kita bisa menggunakan convention dari GROM
	ID        string
	FirstName string
	LastName  string
}

func TestQueryNonModel(t *testing.T) {
	var users []UserResponse

	//INFO: kita mengguankan struct model User tapi data nya kita simpan ke struct UserResponse
	err := db.Model(&User{}).Select("id", "first_name", "last_name").Find(&users).Error
	fmt.Println(users)
	for _, user := range users {
		fmt.Println(user)
	}
	assert.Nil(t, err)
	assert.Equal(t, 13, len(users))
}

// INFO: Update
func TestUpdate(t *testing.T) {
	var user User
	result := db.Take(&user, "id = ?", "1")
	assert.Nil(t, result.Error)
	fmt.Println(user)

	//INFO: Update Data
	user.Name.FirstName = "Fian"
	user.Name.MiddleName = "Cakep"
	user.Password = "password123"
	result = db.Save(&user)
	assert.Nil(t, result.Error)
}

func TestSelectedColumns(t *testing.T) {
	result := db.Model(&User{}).Where("id = ?", "1").Updates(map[string]interface{}{
		"middle_name": "",
		"last_name":   "Cakep",
	})
	assert.Nil(t, result.Error)

	result = db.Model(&User{}).Where("id = ?", "1").Update("password", "diubahlagi")
	assert.Nil(t, result.Error)

	//INFO: jika kita ingin melakukan updat menggunakan struct yang berbeda tambahkan method Model()
	//result = db.Model(&User{}).Where("id = ?", "1").Updates(User{
	result = db.Where("id = ?", "1").Updates(User{
		Name: Name{
			FirstName: "Alfian",
			LastName:  "Ganteng",
		},
	})
	assert.Nil(t, result.Error)

	user := User{}
	err := db.Where("id = ?", "1").Take(&user).Error
	fmt.Println(user)
	assert.Nil(t, err)
}

// INFO: Auto Increment
func TestAutoIncrement(t *testing.T) {
	userLogs := []UserLog{}
	for i := 0; i < 10; i++ {
		userLog := UserLog{
			UserId: "1",
			Action: "Test Action",
		}
		userLogs = append(userLogs, userLog)
	}
	response := db.Create(&userLogs)
	assert.Nil(t, response.Error)
	assert.Equal(t, 10, len(userLogs))
}

// INFO: Upsert
func TestUpsert(t *testing.T) {
	userLog := UserLog{
		UserId: "1",
		Action: "Test Action",
	}
	//INFO: ini akan melakukan create karena tidak ada data ID
	err := db.Save(&userLog).Error // create
	assert.Nil(t, err)
	fmt.Println(userLog)

	//INFO: karena ini ada ID maka akan dilakukan update
	userLog.ID = 2
	err = db.Save(&userLog).Error // update
	assert.Nil(t, err)

}

func TestSaveOrUpdateNonAutoIncrement(t *testing.T) {
	user := User{
		ID: "99",
		Name: Name{
			FirstName: "FirstName 99s",
		},
	}

	err := db.Save(&user).Error // create
	assert.Nil(t, err)

	user.Name.FirstName = "FirstName 99 updated"
	err = db.Save(&user).Error
	assert.Nil(t, err)
}

func TestConflict(t *testing.T) {
	user := User{
		ID: "88",
		Name: Name{
			FirstName: "FirstName 88 Updated",
		},
	}

	err := db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&user).Error // create
	assert.Nil(t, err)
}

// INFO: Delete
func TestDelete(t *testing.T) {
	var user User
	result := db.First(&user, "id = ?", "88")
	assert.Nil(t, result.Error)
	result = db.Delete(&user)
	assert.Nil(t, result.Error)

	result = db.Delete(&User{}, "id = ?", "99")
	assert.Nil(t, result.Error)

	result = db.Where("id = ?", "77").Delete(&User{})
	assert.Nil(t, result.Error)
}

// INFO: Soft Delete
func TestSoftDelete(t *testing.T) {
	todo := Todo{UserId: "1", Title: "Todo 1", Description: "Isi todo 1"}
	result := db.Create(&todo)
	assert.Nil(t, result.Error)

	result = db.Delete(&todo)
	assert.Nil(t, result.Error)
	assert.NotNil(t, todo.DeletedAt)

	var todos []Todo
	result = db.Find(&todos)
	assert.Nil(t, result.Error)
	assert.NotNil(t, 0, len(todos))
}

func TestUnscoped(t *testing.T) {
	var todo Todo
	result := db.Unscoped().Take(&todo, "id = ?", 1)
	fmt.Println(todo)
	assert.Nil(t, result.Error)
	assert.NotNil(t, todo.DeletedAt)

	result = db.Unscoped().Delete(&todo)
	assert.Nil(t, result.Error)
}

// INFO: Lock
func TestLock(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		user := User{}
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&user, "id = ?", "1").Error
		if err != nil {
			return err
		}

		//INFO: update user
		user.Name.FirstName = "Alfian"
		user.Name.MiddleName = "Yulianto"
		user.Name.LastName = "Ganteng"
		user.Password = "rahasia"
		return tx.Save(&user).Error
	})
	assert.Nil(t, err)
}

// INFO: One to One
func TestCreateWallet(t *testing.T) {
	wallet := Wallet{
		ID:      1,
		UserId:  "1",
		Balance: 1000000,
	}
	err := db.Create(&wallet).Error
	assert.Nil(t, err)
}

func TestNotRetrieveRelation(t *testing.T) {
	var user User
	err := db.Model(&user).Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)

	assert.Equal(t, "1", user.ID)
	assert.NotEqual(t, int64(1), user.Wallet.ID)
}

func TestRetrieveRelation(t *testing.T) {
	user := User{}
	err := db.Preload("Wallet").First(&user).Error
	assert.Nil(t, err)
	fmt.Println(user)

	assert.Equal(t, "1", user.ID)
	assert.Equal(t, int64(1), user.Wallet.ID)
}

func TestRetrieveRelationJoin(t *testing.T) {
	//INFO: dengan mengguankan Joins() akan melakukan sekali query saja
	user := User{}
	err := db.Joins("Wallet").Take(&user, "users.id = ?", "1").Error
	assert.Nil(t, err)
	fmt.Println(user)

	assert.Equal(t, "1", user.ID)
	assert.Equal(t, int64(1), user.Wallet.ID)
}

//INFO:Auto Upsert Relation

func TestAutoCreateUpdate(t *testing.T) {
	user := User{
		ID:       "20",
		Password: "rahasia",
		Name: Name{
			FirstName: "FirstName 20",
			LastName:  "LastName 20",
		},

		//INFO: ketika data Wallet 20 tidak ada maka akan create jika ada maka akan melakukan update data
		Wallet: Wallet{
			ID:      20,
			UserId:  "20",
			Balance: 1000000,
		},
	}

	err := db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&user).Error
	assert.Nil(t, err)
}

func TestSkipAutoCreateUpdate(t *testing.T) {
	user := User{
		ID:       "21",
		Password: "rahasia",
		Name: Name{
			FirstName: "FirstName 21",
			LastName:  "LastName 21",
		},
		Wallet: Wallet{
			ID:      21,
			UserId:  "21",
			Balance: 1000000,
		},
	}

	//INFO: Omit(clause.Associations tidak akan melakukann create or update pada relasi nya
	err := db.Omit(clause.Associations).Create(&user).Error
	assert.Nil(t, err)
}

//INFO: One to Many

func TestUserAndAddresses(t *testing.T) {
	user := User{
		ID:       "2",
		Password: "rahasia",
		Name: Name{
			FirstName: "FirstName 2",
		},
		Wallet: Wallet{
			ID:      2,
			UserId:  "2",
			Balance: 1000000,
		},
		Addresses: []Address{
			{
				UserId:  "2",
				Address: "Jalan A",
			},
			{
				UserId:  "2",
				Address: "Jalan B",
			},
		},
	}

	err := db.Save(&user).Error
	assert.Nil(t, err)
}

func TestPreloadJoinOneToMany(t *testing.T) {
	var user []User
	err := db.Preload("Addresses").Joins("Wallet").Take(&user, "users.id = ?", "50").Error
	fmt.Println(user)
	assert.Nil(t, err)
}

// INFO: Belong To
func TestBelongToOneToMany(t *testing.T) {
	fmt.Println("Preload")
	var addresses []Address
	err := db.Preload("User").Find(&addresses).Error
	assert.Nil(t, err)
	fmt.Println(addresses)

	fmt.Println("Joins")
	addresses = []Address{}
	err = db.Joins("User").Find(&addresses).Error
	assert.Nil(t, err)
	fmt.Println(addresses)
}
func TestBelongToOneToOne(t *testing.T) {
	fmt.Println("Preload")
	var wallets []Wallet
	err := db.Preload("User").Find(&wallets).Error
	assert.Nil(t, err)
	for _, wallet := range wallets {
		fmt.Println(wallet.User)
	}
	fmt.Println(len(wallets))
	fmt.Println(wallets)

	fmt.Println("Joins")
	wallets = []Wallet{}
	err = db.Joins("User").Find(&wallets).Error
	assert.Nil(t, err)
	fmt.Println(wallets)
}

// INFO: Many To Many
func TestManyToMany(t *testing.T) {
	product := Product{
		ID:    "P001",
		Name:  "Contoh Product",
		Price: 5000,
	}

	// INFO: Create Product
	err := db.Create(&product).Error
	assert.Nil(t, err)

	//INFO: Table() digunakan untuk create langsung ke database tanpa perlu membuat sebuah Model Struct
	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "1",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)

	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "2",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)
}

func TestPreloadManyToMany(t *testing.T) {
	product := Product{}
	err := db.Preload("LikedByUsers").First(&product).Error
	assert.Nil(t, err)
	fmt.Println(product)
	for _, user := range product.LikedByUsers {
		fmt.Println(user)
	}
}

//INFO: Association Mode

func TestAssociationFind(t *testing.T) {
	//INFO: kasus kita ingin mengambil data user berdasarkan product tertentu
	product := Product{}
	err := db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	users := []User{}
	//INFO: method yang ada di Association termasuk Find() balikannya error
	err = db.Model(&product).Where("first_name like ?", "Alfian").Association("LikedByUsers").Find(&users)
	assert.Nil(t, err)
	fmt.Println(users)
}

func TestAssiciationAppend(t *testing.T) {
	user := User{}
	err := db.Take(&user, "id =  ?", "3").Error
	assert.Nil(t, err)

	product := Product{}
	err = db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	//INFO: menambah data ke pivot table
	err = db.Model(&product).Association("LikedByUsers").Append(&user)
	assert.Nil(t, err)
}

func TestAssociationReplace(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {

		var user User
		err := tx.Take(&user, "id = ?", "1").Error
		if err != nil {
			return err
		}
		fmt.Println(user)

		wallet := Wallet{
			ID:      12,
			UserId:  "1",
			Balance: 5000000,
		}
		//INFO: Replace() untuk mengganti
		return tx.Model(&user).Association("Wallet").Replace(&wallet)
	})
	assert.Nil(t, err)
}

func TestAssiciationDelete(t *testing.T) {
	user := User{}
	err := db.Take(&user, "id =  ?", "3").Error
	assert.Nil(t, err)

	product := Product{}
	err = db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	//INFO: menghapus data user tertentu dari product
	err = db.Model(&product).Association("LikedByUsers").Delete(&user)
	assert.Nil(t, err)
}

func TestAssiciationClear(t *testing.T) {
	product := Product{}
	err := db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	//INFO: menghapus semua data user dari product
	err = db.Model(&product).Association("LikedByUsers").Clear()
	assert.Nil(t, err)
}

//INFO: Preloading

func TestPreloadingWithCondition(t *testing.T) {
	var user User
	err := db.Preload("Wallet", "balance = ?", "23000").First(&user).Error
	assert.Nil(t, err)
	fmt.Println(user)
	assert.Empty(t, user.Wallet)
}

func TestNestedPreloading(t *testing.T) {
	var wallet Wallet
	err := db.Preload("User.Addresses").Find(&wallet, "id = ?", "1").Error
	assert.Nil(t, err)
	fmt.Println(wallet)
}

func TestPreloadAll(t *testing.T) {
	var user User
	err := db.Preload(clause.Associations).Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)
	fmt.Println(user)
}

//INFO: Join

func TestJoinQuery(t *testing.T) {
	users := []User{}
	err := db.Joins("join wallets on users.id = wallets.user_id").Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
	assert.Equal(t, 4, len(users))

	//INFO: default method Joins() adalah leftJoin
	users = []User{}
	err = db.Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
	assert.Equal(t, 16, len(users))
}

func TestJoinQueryCondition(t *testing.T) {
	users := []User{}
	err := db.Joins("join wallets on users.id = wallets.user_id and wallets.balance = ?", 23000).Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
	assert.Equal(t, 1, len(users))

	users = []User{}
	db.Joins("Wallet").Where("Wallet.balance = ?", 23000).Find(&users)
	fmt.Println(users)
	assert.Equal(t, 1, len(users))
}

//INFO: Query Aggregation

func TestCount(t *testing.T) {
	var count int64
	err := db.Model(&User{}).Joins("Wallet").Where("Wallet.balance = ?", 23000).Count(&count).Error
	assert.Nil(t, err)
	assert.Equal(t, int64(1), count)
}

type AggregationResult struct {
	TotalBalance, MaxBalance, MinBalance int64
	AvgBalance                           float64
}

func TestAggregatioin(t *testing.T) {
	var result AggregationResult
	err := db.Model(&Wallet{}).Select("sum(balance) as total_balance, max(balance) as max_balance, min(balance) as min_balance, avg(balance) as avg_balance").Take(&result).Error
	assert.Nil(t, err)
	fmt.Println(result)
	assert.Equal(t, int64(3023000), result.TotalBalance)
	assert.Equal(t, int64(1000000), result.MaxBalance)
	assert.Equal(t, int64(23000), result.MinBalance)
	assert.Equal(t, float64(755750), result.AvgBalance)
}

func TestGroupByHaving(t *testing.T) {
	var result AggregationResult
	err := db.Model(&Wallet{}).Select("sum(balance) as total_balance, max(balance) as max_balance, min(balance) as min_balance, avg(balance) as avg_balance").Joins("User").Group("User.id").Find(&result).Error
	assert.Nil(t, err)
	fmt.Println(result)
}

//INFO: Context

func TestContext(t *testing.T) {
	ctx := context.Background()

	var users []User
	err := db.WithContext(ctx).Find(&users).Error
	assert.Nil(t, err)
	fmt.Println(users)
	assert.Equal(t, 16, len(users))
}

// INFO: Scope
func MiskinWalletBalance(db *gorm.DB) *gorm.DB {
	return db.Where("balance <= ?", 23000)
}

func TestSopes(t *testing.T) {
	var wallets []Wallet
	err := db.Scopes(MiskinWalletBalance).Find(&wallets).Error
	assert.Nil(t, err)
	fmt.Println(wallets)
	assert.Equal(t, 1, len(wallets))
}

//INFO: Migrator

func TestMigrator(t *testing.T) {
	err := db.Migrator().AutoMigrate(&GuestBook{})
	assert.Nil(t, err)
}
