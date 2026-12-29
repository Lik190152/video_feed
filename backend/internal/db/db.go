package db

import (
	"feed_video/internal/account"
	"feed_video/internal/config"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewDB 根据配置连接 MySQL，并返回 GORM 的数据库句柄 (*gorm.DB)
func NewDB(dbcfg config.DatabaseConfig) (*gorm.DB, error) {
	// 1. 按 MySQL 驱动规定的格式拼出连接字符串（DSN）
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbcfg.User,
		dbcfg.Password,
		dbcfg.Host,
		dbcfg.Port,
		dbcfg.DBName,
	)
	//用 GORM 打开连接；连不上（比如密码错、端口没开、库不存在）会在这里返回 err
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&account.Account{})
}

// CloseDB 关闭底层 SQL 连接池，一般在 main 里配合 defer 使用
func CloseDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
