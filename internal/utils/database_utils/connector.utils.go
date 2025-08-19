package database_utils

import (
	"fmt"
	config "golang_ss/configs"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectToDatabase(appConfig *config.AppConfig) *gorm.DB {
	uName := appConfig.Database.User
	pwd := appConfig.Database.Password
	host := appConfig.Database.Host
	port := appConfig.Database.Port
	dbName := appConfig.Database.DatabaseName

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", uName, pwd, host, port, dbName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	return db
}

func AutoMigrate(db *gorm.DB, models ...any) {
	db.AutoMigrate(models...)
}
