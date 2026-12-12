package repository

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// var Pg *gorm.DB

// type OrderRepository struct {
// 	db *gorm.DB
// }

// func NewOrderRepository(db *gorm.DB) *OrderRepository {

// }

func InitPgsql() *gorm.DB {

	var Pg *gorm.DB

	// dsn := "host=localhost user=postgres password=postgres dbname=order_db port=5432 sslmode=disable TimeZone=Asia/Shanghai"
	// dsn := "postgresql://handsomeboy:pgsql6432@192.168.74.128:6432/handsomeboy"

	var dsn string
	host := os.Getenv("PGSQL_DB_HOST")
	port := os.Getenv("PGSQL_DB_PORT")
	user := os.Getenv("PGSQL_DB_USER")
	password := os.Getenv("PGSQL_DB_PASSWORD")
	database := os.Getenv("PGSQL_DB_DATABASE")
	if host == "" || port == "" || user == "" || password == "" || database == "" {
		// dsn = "postgresql://handsomeboy:pgsql6432@127.0.0.1:5432/handsomeboy"
		dsn = "postgresql://handsomeboy:pgsql6432@127.0.0.1:6432/handsomeboy"
		slog.Info("pgsql config empty")
	} else {
		dsn = fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
			user,
			password,
			host,
			port,
			database,
		)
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
	Pg, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	// 获取通用数据库对象，配置连接池
	sqlDB, err := Pg.DB()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB.SetMaxIdleConns(10)                              // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100)                             // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(1) * time.Hour) // 连接最大存活时间

	fmt.Println("✅ postgresql数据库连接成功!")

	return Pg
}
