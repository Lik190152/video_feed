package http

import (
	"log"

	"github.com/gin-gonic/gin"
)

// SetRouter 负责组装并返回配置好所有路由的 Gin 引擎 (*gin.Engine)
func SetRouter() *gin.Engine {
	r := gin.Default()

	//不信任任何代理请求头，防止客户端伪造真实 IP
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Printf("SetTrustedProxies failed: %v", err)
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
