package config

import (
	"fmt"

	"github.com/jinzhu/gorm"
)

var (
	db *gorm.DB
)

func Connect() {
	d, err := gorm.Open("mysql", "user:password@/dbname?charset=utf8&parseTime=True&loc=Local")

	if err != nil {
		panic(err)
	}

	fmt.Printf("Connect database mysql")

	db = d
}

func GetDB() *gorm.DB {
	return db
}
