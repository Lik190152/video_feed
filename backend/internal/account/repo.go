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
