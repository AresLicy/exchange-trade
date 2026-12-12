package repository

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// var Pg *gorm.DB

// type OrderRepository struct {
// 	db *gorm.DB
// }

// func NewOrderRepository(db *gorm.DB) *OrderRepository {

// }

func InitMysql() *gorm.DB {

	var My *gorm.DB

	var dsn string
	host := os.Getenv("MYSQL_DB_HOST")
	port := os.Getenv("MYSQL_DB_PORT")
	user := os.Getenv("MYSQL_DB_USER")
	password := os.Getenv("MYSQL_DB_PASSWORD")
	database := os.Getenv("MYSQL_DB_DATABASE")
	if host == "" || port == "" || user == "" || password == "" || database == "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			user, password, host, port, database)
		slog.Info("mysql config empty")
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			user, password, host, port, database)
	}

	// 配置 GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 打印 SQL 日志
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
	}

	// 连接数据库
	var err error
	My, err = gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	// 获取通用数据库对象，配置连接池
	sqlDB, err := My.DB()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB.SetMaxIdleConns(10)                              // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)                             // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(1) * time.Hour) // 连接最大存活时间

	fmt.Println("✅ mysql数据库连接成功!")

	return My
}
