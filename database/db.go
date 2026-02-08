package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	db, err := gorm.Open(
		sqlite.Open("file:shopping.db?cache=shared"),
		&gorm.Config{},
	)
	if err != nil {
		panic(err)
	}
	DB = db
}
