package account

import (
	"context"
	"errors"
	"feed_video/internal/auth"
	"strings"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// （业务逻辑层），负责密码加密、业务规则
type AccountService struct {
	accountRepository *AccountRepository
}

// 改名业务的哨兵错误，供 handler 用 errors.Is 区分不同 HTTP 状态码
var (
	ErrUsernameTaken       = errors.New("username already exists")
	ErrNewUsernameRequired = errors.New("new_username is required")
)

// NewAccountService 创建 service 实例，把仓库 repo 注入进来（依赖注入）
func NewAccountService(accountRepository *AccountRepository) *AccountService {
	return &AccountService{accountRepository: accountRepository}
}

// CreateAccount 注册新账号：先把明文密码加密成 bcrypt 哈希，再交给 repo 落库
func (as *AccountService) CreateAccount(ctx context.Context, account *Account) error {
	// bcrypt.DefaultCost = 10，生成的密文以 $2a$10$ 开头
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(account.Password), bcrypt.DefaultCost)

	if err != nil {
		return err
	}
	account.Password = string(passwordHash)
	return as.accountRepository.CreateAccount(ctx, account)
}

// FindByID 按主键 id 查询账号，直接委托给 repo
func (as *AccountService) FindByID(ctx context.Context, id uint) (*Account, error) {
	return as.accountRepository.FindByID(ctx, id)
}

// FindByUsername 按用户名查询账号，直接委托给 repo
func (as *AccountService) FindByUsername(ctx context.Context, username string) (*Account, error) {
	return as.accountRepository.FindByUsername(ctx, username)
}

// Login 校验用户名与密码，通过后签发双 Token 并落库保存
func (as *AccountService) Login(ctx context.Context, username, password string) (string, string, error) {
	// 1. 查出账号记录（内含注册时存好的 bcrypt 密码哈希）
	account, err := as.FindByUsername(ctx, username)
	if err != nil {
		return "", "", err
	}
	// 2. 校验密码：第 1 个参数是库里的密文，第 2 个参数是用户输入的明文
	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(password)); err != nil {
		return "", "", err
	}
	// 3. 签发 15 分钟有效期的 JWT AccessToken
	accessToken, err := auth.GenerateToken(account.ID, account.Username)
	if err != nil {
		return "", "", err
	}
	// 4. 生成 64 位随机十六进制 RefreshToken
	refreshToken, err := auth.GenerateRefreshToken(account.ID)
	if err != nil {
		return "", "", err
	}
	// 5. 把双 Token 写入 MySQL（M8 阶段还会在这里同步写入 Redis 缓存
	if err := as.accountRepository.Login(ctx, account.ID, accessToken, refreshToken); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

// Logout 登出账号：清空数据库中保存的 token 与 refresh_token，使旧 token 立即失效
func (as *AccountService) Logout(ctx context.Context, accountID uint) error {
	account, err := as.FindByID(ctx, accountID)
	if err != nil {
		return err
	}
	if account.Token == "" {
		return nil
	}
	return as.accountRepository.Logout(ctx, account.ID)
}

// Rename 修改用户名并签发包含新用户名的 JWT，旧 Token 自动失效
func (as *AccountService) Rename(ctx context.Context, accountID uint, newUsername string) (string, error) {
	if newUsername == "" {
		return "", ErrNewUsernameRequired
	}

	// 1. 先用新用户名签发新的 JWT
	token, err := auth.GenerateToken(accountID, newUsername)
	if err != nil {
		return "", err
	}

	// 2. 在事务中同时改名并覆盖新 Token；若触发 MySQL 1062 唯一键冲突则翻译为 ErrUsernameTaken
	if err := as.accountRepository.RenameWithToken(ctx, accountID, newUsername, token); err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return "", ErrUsernameTaken
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", err
		}
		return "", err
	}
	return token, nil
}

// ChangePassword 校验旧密码后更新为新密码哈希，并强制登出使旧双 Token 全部作废
func (as *AccountService) ChangePassword(ctx context.Context, username, oldPassword, newPassword string) error {
	account, err := as.FindByUsername(ctx, username)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(oldPassword)); err != nil {
		return err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := as.accountRepository.ChangePassword(ctx, account.ID, string(passwordHash)); err != nil {
		return err
	}
	return as.Logout(ctx, account.ID)
}

// FindAll 查询所有账号
func (as *AccountService) FindAll(ctx context.Context) ([]*Account, error) {
	return as.accountRepository.FindAll(ctx)
}

// RefreshAccessToken 凭有效的 refresh_token 免密换取新的 15 分钟 JWT（M8 接入 Redis 后会优先查缓存）
func (as *AccountService) RefreshAccessToken(ctx context.Context, refreshToken string) (string, uint, string, error) {
	if refreshToken == "" {
		return "", 0, "", errors.New("refresh token is empty")
	}
	accounts, err := as.FindAll(ctx)
	if err != nil {
		return "", 0, "", err
	}
	for _, acc := range accounts {
		if acc.RefreshToken == refreshToken {
			newToken, err := auth.GenerateToken(acc.ID, acc.Username)
			if err != nil {
				return "", 0, "", err
			}
			if err := as.accountRepository.UpdateToken(ctx, acc.ID, newToken); err != nil {
				return "", 0, "", err
			}
			return newToken, acc.ID, acc.Username, nil
		}
	}
	return "", 0, "", errors.New("invalid refresh token")
}

// UpdateProfile 按需更新个人简介与头像地址（自动裁剪首尾空白字符）
func (as *AccountService) UpdateProfile(ctx context.Context, accountID uint, req *UpdateProfileRequest) error {
	updates := map[string]interface{}{}
	if req.Bio != "" {
		updates["bio"] = strings.TrimSpace(req.Bio)
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = strings.TrimSpace(req.AvatarURL)
	}
	if len(updates) == 0 {
		return errors.New("nothing to update")
	}
	return as.accountRepository.UpdateFields(ctx, accountID, updates)
}
