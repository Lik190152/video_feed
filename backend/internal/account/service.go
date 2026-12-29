package account

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

// （业务逻辑层），负责密码加密、业务规则
type AccountService struct {
	accountRepository *AccountRepository
}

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
