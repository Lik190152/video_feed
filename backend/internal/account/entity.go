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
