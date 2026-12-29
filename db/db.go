package db

import (
	"os"
	"web-go/models"

	"github.com/libtnb/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	os.MkdirAll("data", 0755)
	var err error
	DB, err = gorm.Open(sqlite.Open("data/data.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	DB.AutoMigrate(&models.User{})
}
