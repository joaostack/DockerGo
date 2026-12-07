package models

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB

func OpenDB() {
	var err error
	Database, err = gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		panic("Error on Db connection!")
	}

	//Database.AutoMigrate(&User{})
}
