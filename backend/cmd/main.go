package main

import (
	"feed_video/internal/config"
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
)

func main() {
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

	// 3. 初始化 Gin 路由并挂上心跳接口（和 M1.2 一样）
	r := gin.Default()

	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 4. 用配置文件里读出来的端口号启动
	log.Printf("Server is running on port %d", cfg.Server.Port)
	if err := r.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
