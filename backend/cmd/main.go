package main

import (
	"feed_video/internal/config"
	"feed_video/internal/db"
	apphttp "feed_video/internal/http"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func main() {
	// 0. 加载当前工作目录（backend/）下的 .env 环境变量文件（如 JWT_SECRET）
	if err := godotenv.Load(); err != nil {
		log.Printf(".env not found; continuing")
	}
	// 1. 决定去哪找配置文件：优先看环境变量 CONFIG_PATH，没设就默认找 configs/config.yaml
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/config.yaml"
	}
	log.Printf("Loading config from %s", configPath)

	// 2. 调用刚写的 LoadLocalDev 把配置装进 cfg 盒子里
	cfg, useDefault, err := config.LoadLocalDev(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	if useDefault {
		log.Printf("Config %s not found, use default config", configPath)
	} else {
		log.Printf("Config load from file %s", configPath)
	}

	// 3. 连接 MySQL 数据库（必需依赖，连不上直接退出）
	sqlDB, err := db.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}
	// 自动建表/迁移表结构（失败就立刻退出，避免带着缺表的环境继续跑）
	if err := db.AutoMigrate(sqlDB); err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}
	// defer 保证 main 退出前关闭数据库连接池
	defer db.CloseDB(sqlDB)
	log.Printf("Database connected: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)

	// 4. 初始化 Gin 路由并挂上心跳接口
	r := apphttp.SetRouter(sqlDB)

	log.Printf("Server is running on port %d", cfg.Server.Port)
	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
