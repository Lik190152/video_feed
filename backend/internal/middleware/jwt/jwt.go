package jwt

import (
	"errors"
	"feed_video/internal/account"
	"feed_video/internal/auth"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth(accountRepo *account.AccountRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 检查是否携带 Authorization 请求头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			return
		}
		// 2. 按空格拆成两段，检查格式是否为 "Bearer <token>"（EqualFold 忽略大小写匹配 Bearer）
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		tokenString := parts[1]
		// 3. 解析并校验 JWT 签名与过期时间
		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}
		// 4. 核对服务端当前存储的有效 token（防止已登出/改名/改密后的旧 token 继续使用）
		check(c, claims, tokenString, accountRepo)

	}
}

// check 查库比对 token 是否仍处于生效状态（M8 阶段会在此处先查 Redis 缓存，未命中再查 DB 兜底）
func check(c *gin.Context, claims *auth.Claims, tokenString string, accountRepo *account.AccountRepository) {
	accountInfo, err := accountRepo.FindByID(c.Request.Context(), claims.AccountID)
	if err != nil || accountInfo.Token == "" || accountInfo.Token != tokenString {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
		return
	}
	// 鉴权通过：把当前登录用户身份写入 Gin 上下文，并放行到后续 Handler
	c.Set("accountID", claims.AccountID)
	c.Set("username", claims.Username)
	c.Next()
}

// GetAccountID 供其他业务包（如 video/social/feed）从 Gin 上下文取出当前登录用户的 accountID
func GetAccountID(c *gin.Context) (uint, error) {
	uidValue, exists := c.Get("accountID")
	if !exists {
		return 0, errors.New("accountID not found")
	}
	accountID, ok := uidValue.(uint)
	if !ok {
		return 0, errors.New("accountID has invalid type")
	}
	return accountID, nil
}

// GetUsername 供其他业务包从 Gin 上下文取出当前登录用户的 username
func GetUsername(c *gin.Context) (string, error) {
	val, exists := c.Get("username")
	if !exists {
		return "", errors.New("username not found")
	}
	username, ok := val.(string)
	if !ok {
		return "", errors.New("username has invalid type")
	}
	return username, nil
}
