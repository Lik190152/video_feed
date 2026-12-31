package http

import (
	"feed_video/internal/account"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetRouter 负责组装并返回配置好所有路由的 Gin 引擎 (*gin.Engine)
func SetRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	//不信任任何代理请求头，防止客户端伪造真实 IP
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 组装账号模块（依赖链：db -> repo -> service -> handler
	accountRepository := account.NewAccountRepository(db)
	accountService := account.NewAccountService(accountRepository)
	accountHandler := account.NewAccountHandler(accountService)
	// r.Group 给这组接口统一加上 /account 路径前缀
	accountGroup := r.Group("/account")
	{
		accountGroup.POST("/register", accountHandler.CreateAccount)
		accountGroup.POST("/login", accountHandler.Login)
		accountGroup.POST("/findByID", accountHandler.FindByID)
		accountGroup.POST("/findByUsername", accountHandler.FindByUsername)
	}
	return r
}
