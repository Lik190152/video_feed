package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// cachedSecret 在内存中缓存密钥字节切片，避免每次签发/解析都重复读取环境变量
var cachedSecrt []byte

// jwtSecret 懒加载获取 JWT 签名密钥
func jwtSecret() []byte {
	if cachedSecrt != nil {
		return cachedSecrt
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// 未配置 JWT_SECRET 时自动生成 32 字节随机密钥兜底（注意：进程重启后旧 token 会全部失效）
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			log.Printf("FATAL: cannot generate JWT secret: %v", err)
			cachedSecrt = []byte("fallback-unsafe-key-change-me")
			return cachedSecrt
		}
		secret = hex.EncodeToString(b)
		log.Printf("WARNING: JWT_SECRET not set, generated random key. All tokens invalid on restart.")
	}
	cachedSecrt = []byte(secret)
	return cachedSecrt
}

// Claims 定义写进 JWT 载荷（Payload）里的信息：自定义业务字段 + JWT 标准字段
type Claims struct {
	AccountID uint   `json:"account_id"`
	Username  string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 为指定用户签发有效期 15 分钟的 Access Token（HS256 对称签名）
func GenerateToken(accountID uint, username string) (string, error) {
	now := time.Now()

	claims := Claims{
		AccountID: accountID,
		Username:  username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret())
}

// GenerateRefreshToken 生成 64 位十六进制随机字符串作为刷新令牌
func GenerateRefreshToken(accountID uint) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// ParseToken 解析并校验 JWT 字符串，返回其中的 Claims 载荷
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return jwtSecret(), nil
		},
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
