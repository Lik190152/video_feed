package apierror

import (
	"errors"
	"net/http"

	"gorm.io/gorm"
)

// 业务层通用的“哨兵错误”，方便 service 返回、handler 统一翻译成 HTTP 状态码
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrValidation   = errors.New("validation error")
)

// ClassifyHTTPStatus 把 Go 错误翻译成对应的 HTTP 状态码
func ClassifyHTTPStatus(err error) int {
	// switch 后面不写条件，相当于从上到下依次判断每个 case（类似 if / else if）
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrUnauthorized):
		return http.StatusUnauthorized // 401 未登录 / 没权限
	case errors.Is(err, ErrValidation):
		return http.StatusBadRequest // 400 参数不对
	case errors.Is(err, gorm.ErrRecordNotFound):
		return http.StatusNotFound // 404 查无此记录
	default:
		return http.StatusInternalServerError // 500 其他未知错误
	}
}
