package mysql

import (
	"fmt"
	"bookrepository/config/toml"
	"bookrepository/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var _db *gorm.DB

func init() {
	username := toml.GetConfig().Mysql.User     // this is for db username connection
	password := toml.GetConfig().Mysql.Password // this is for db password connection
	host := toml.GetConfig().Mysql.Host         // this is for db host connection
	port := toml.GetConfig().Mysql.Port         // this is for db port connection
	dbname := toml.GetConfig().Mysql.DbName     // this is for db name connection
	timeout := "10s"                            // if connection time > 10s, then timeout

	// dsn == Data Source Name
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8&parseTime=True&loc=Local&timeout=%s", username, password, host, port, dbname, timeout)
	fmt.Println(dsn)
	var err error

	_db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		//no config for now but we can add loggers
	})

	if err != nil {
		fmt.Println(err)
	}

	sqlDB, _ := _db.DB() // initialise a DB object
	_db.AutoMigrate(
		// state your entities here to intialise
		&entity.BookEntity{},
		&entity.CharacterEntity{},
	)

	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(20)
}

func GetDB() *gorm.DB {
	return _db
}

func Save(value interface{}) {
	result := _db.Save(value)
	if result.RowsAffected > 0 {
		fmt.Println("No Rows affected")
	}
}


