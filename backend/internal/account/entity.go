package account

type Account struct {
	// 主键，自增 ID
	ID           uint   `gorm:"primaryKey" json:"id"`
	Username     string `gorm:"unique" json:"username"`
	Password     string `json:"-"`
	Token        string `json:"-"`
	RefreshToken string `json:"-"`
	AvatarURL    string `gorm:"type:varchar(512)" json:"avatar_url,omitempty"` // 头像地址，空值时不返回该字段
	Bio          string `gorm:"type:varchar(255)" json:"bio,omitempty"`        // 个人简介，空值时不返回该字段
}

// CreateAccountRequest 是注册接口 POST /account/register 收到的 JSON 请求体
type CreateAccountRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// FindByIDRequest 是 POST /account/findByID 收到的 JSON 请求体
type FindByIDRequest struct {
	ID uint `json:"id"`
}

// FindByUsernameRequest 是 POST /account/findByUsername 收到的 JSON 请求体
type FindByUsernameRequest struct {
	Username string `json:"username"`
}

// LoginRequest 是登录接口 POST /account/login 收到的 JSON 请求体
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse 是登录成功后返回给前端的 JSON 数据（字段名与原项目前端严格对齐）
type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	AccountID    uint   `json:"account_id"`
	Username     string `json:"username"`
}

// RenameRequest 是改名接口 POST /account/rename 收到的 JSON 请求体
type RenameRequest struct {
	NewUsername string `json:"new_username"`
}

// ChangePasswordRequest 是修改密码接口 POST /account/changePassword 收到的 JSON 请求体
type ChangePasswordRequest struct {
	Username    string `json:"username"`
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// RefreshRequest 是刷新令牌接口 POST /account/refresh 收到的 JSON 请求体
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// UpdateProfileRequest 是更新个人资料接口 POST /account/updateProfile 收到的 JSON 请求体
type UpdateProfileRequest struct {
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}
