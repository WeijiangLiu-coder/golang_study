package errorx

import "net/http"

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

// 实现error接口
func (e *Error) Error() string {
	return e.Message
}

// NewError 新建自定义错误
func NewError(code int, message string, status int) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Status:  status,
	}
}

// 预定义常见错误
var (
	// 解析配置文件错误
	ErrLoadConfig = NewError(1001, "加载配置文件错误", http.StatusInternalServerError)
	ErrReadConfig = NewError(1002, "解析配置文件错误", http.StatusInternalServerError)

	// 数据库相关错误
	ErrDBConnect = NewError(2001, "数据库连接失败", http.StatusInternalServerError)
	ErrDBQuery   = NewError(2002, "数据库查询失败", http.StatusInternalServerError)
	ErrDBSave    = NewError(2003, "数据保存失败", http.StatusInternalServerError)
	ErrDBDel     = NewError(2004, "数据删除失败", http.StatusInternalServerError)

	// 认证相关错误
	ErrAuthFailed      = NewError(3001, "认证失败，请重新登录", http.StatusUnauthorized)
	ErrTokenInvalid    = NewError(3002, "无效的令牌", http.StatusUnauthorized)
	ErrTokenExpired    = NewError(3003, "令牌已过期", http.StatusUnauthorized)
	ErrNoPermission    = NewError(3004, "没有操作权限", http.StatusForbidden)
	ErrNoUserName      = NewError(3005, "请填写用户名", http.StatusBadRequest)
	ErrNoPassword      = NewError(3006, "请填写密码", http.StatusBadRequest)
	ErrHashPwFailed    = NewError(3007, "密码加密失败", http.StatusInternalServerError)
	ErrChkPwFailed     = NewError(3008, "密码验证失败", http.StatusInternalServerError)
	ErrGeneTokenFailed = NewError(3009, "生成Token失败", http.StatusInternalServerError)

	// 资源相关错误
	ErrUserAlreadyExists     = NewError(4000, "用户已存在", http.StatusBadRequest)
	ErrUserNotFound          = NewError(4001, "用户不存在", http.StatusNotFound)
	ErrPostNotFound          = NewError(4002, "文章不存在", http.StatusNotFound)
	ErrUpDatePostCorrectUser = NewError(4003, "只有文章的作者才能更新自己的文章", http.StatusForbidden)
	ErrDelPostCorrectUser    = NewError(4004, "只有文章的作者才能删除自己的文章", http.StatusForbidden)
	ErrCommentNotFound       = NewError(4005, "评论不存在", http.StatusNotFound)
	ErrCommentCorrectUser    = NewError(4006, "只有评论的作者才能更新自己的评论", http.StatusForbidden)
	ErrCommentCorrectPost    = NewError(4007, "只可更新文章对应的评论", http.StatusForbidden)

	// 参数相关错误
	ErrInvalidParam = NewError(5001, "无效的参数", http.StatusBadRequest)
)
