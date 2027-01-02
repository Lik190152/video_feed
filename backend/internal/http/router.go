package http

import (
	"feed_video/internal/account"
	"feed_video/internal/middleware/jwt"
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
	// 公开路由组：无需登录即可访问
	accountGroup := r.Group("/account")
	{
		accountGroup.POST("/register", accountHandler.CreateAccount)
		accountGroup.POST("/login", accountHandler.Login)
		accountGroup.POST("/changePassword", accountHandler.ChangePassword)
		accountGroup.POST("/findByID", accountHandler.FindByID)
		accountGroup.POST("/findByUsername", accountHandler.FindByUsername)
		accountGroup.POST("/refresh", accountHandler.Refresh)
	}

	// 受保护子路由组：继承 /account 前缀，挂载 JWTAuth 中间件（必须带有效 Token 才能进）
	protectedAccountGroup := accountGroup.Group("")
	protectedAccountGroup.Use(jwt.JWTAuth(accountRepository))
	{
		protectedAccountGroup.POST("/logout", accountHandler.Logout)
		protectedAccountGroup.POST("/rename", accountHandler.Rename)
		protectedAccountGroup.POST("/updateProfile", accountHandler.UpdateProfile)
	}
	return r

}
