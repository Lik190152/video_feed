package account

import (
	"context"

	"gorm.io/gorm"
)

// 只负责读写数据库，不做业务判断
type AccountRepository struct {
	db *gorm.DB
}

// NewAccountRepository 创建仓库实例
func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// CreateAccount 向 accounts 表插入一条新账号记录
func (ar *AccountRepository) CreateAccount(ctx context.Context, account *Account) error {
	if err := ar.db.WithContext(ctx).Create(account).Error; err != nil {
		return err
	}
	return nil
}

// FindByID 按主键 id 查单个账号；查不到时 GORM 会返回 gorm.ErrRecordNotFound
func (ar *AccountRepository) FindByID(ctx context.Context, id uint) (*Account, error) {
	var account Account
	if err := ar.db.WithContext(ctx).First(&account, id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// FindByUsername 按用户名查单个账号（使用 ? 占位符防 SQL 注入）
func (ar *AccountRepository) FindByUsername(ctx context.Context, username string) (*Account, error) {
	var account Account
	if err := ar.db.WithContext(ctx).Where("username = ?", username).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// Login 登录成功后，把当前生效的 token 和 refresh_token 写入该账号记录
func (ar *AccountRepository) Login(ctx context.Context, id uint, token, refreshToken string) error {
	if err := ar.db.WithContext(ctx).Model(&Account{}).Where("id = ?",
		id).Updates(map[string]interface{}{
		"token":         token,
		"refresh_token": refreshToken,
	}).Error; err != nil {
		return err
	}
	return nil
}

// Logout 登出时清空 token 和 refresh_token（必须用 map 传空字符串，避免 GORM 结构体零值不更新陷阱）
func (ar *AccountRepository) Logout(ctx context.Context, id uint) error {
	if err := ar.db.WithContext(ctx).Model(&Account{}).Where("id = ?", id).Updates(map[string]interface{}{
		"token":         "",
		"refresh_token": "",
	}).Error; err != nil {
		return err
	}
	return nil
}

// RenameWithToken 在同一个数据库事务中同时更新用户名和新 token（任一步失败自动回滚）
func (ar *AccountRepository) RenameWithToken(ctx context.Context, id uint, NewUsername string, token string) error {
	return ar.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 注意：事务内部必须使用 tx，不能用 ar.db
		result := tx.Model(&Account{}).Where("id = ?", id).Update("username", NewUsername)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Model(&Account{}).Where("id = ?", id).Update("token", token).Error; err != nil {
			return err
		}
		return nil
	})
}
