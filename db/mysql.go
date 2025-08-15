package db

import (
	"fmt"
	"hmi_plc_borrow_return_backend/conf"
	"time"

	"hmi_plc_borrow_return_backend/utils"
	"log"
	"os"

	"gorm.io/driver/mysql"
	_ "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Db *gorm.DB

func init() {
	var err error
	var dbConfig = conf.Conf.Db //root:12345678@tcp(127.0.0.1:3306)?charset=utf-8&loc=Local
	url := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.Db,
		dbConfig.Charset)

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logger.Info, // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  false,       // Disable color
		},
	)
	Db, err = gorm.Open(mysql.Open(url), &gorm.Config{Logger: newLogger})

	if err != nil {
		panic(err)
	}

	if Db.Error != nil {
		panic(Db.Error)
	}

	sqlDB, err := Db.DB()
	sqlDB.SetMaxIdleConns(dbConfig.MaxIdle)
	sqlDB.SetMaxOpenConns(dbConfig.MaxOpen)
	logger := utils.Log()
	// Db.SetLogger(logger)
	// Db.LogMode(true)
	logger.Info("mysql connect success")
}
