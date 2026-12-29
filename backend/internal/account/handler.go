package account

import (
	"feed_video/internal/apierror"

	"github.com/gin-gonic/gin"
)

// AccountHandler 是账号模块的HTTP 层，只负责收请求、调 service、回 JSON
type AccountHandler struct {
	accountService *AccountService
}

// NewAccountHandler 创建 handler 实例
func NewAccountHandler(accountService *AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

// CreateAccount 处理 POST /account/register 请求
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	// 1. 解析客户端发来的 JSON 到 req 结构体（传指针 &req）
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(apierror.ClassifyHTTPStatus(err), gin.H{"error": err.Error()})
		return
	}
	// 2. 调用 service 注册（c.Request.Context() 把 HTTP 上下文透传到数据库）
	if err := h.accountService.CreateAccount(c.Request.Context(), &Account{
		Username: req.Username,
		Password: req.Password,
	}); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	// 3. 返回成功响应
	c.JSON(200, gin.H{"message": "account created"})
}
