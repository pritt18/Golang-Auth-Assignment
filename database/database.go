package database

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	_ "modernc.org/sqlite"
)

var DB *gorm.DB

func ConnectDB() {

	database, err := gorm.Open(sqlite.Dialector{
		DriverName: "sqlite",
		DSN:        "users.db",
	}, &gorm.Config{})

	if err != nil {
		fmt.Println("Database Error:", err)
		panic(err)
	}

	DB = database

	fmt.Println("Database connected successfully")
}