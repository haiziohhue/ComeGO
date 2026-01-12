package errs

import (
	"ComeGO/pkg/def"
	"ComeGO/pkg/logger/l"

	"go.uber.org/zap"
)

const (
	NotDefinedErr = 10001 + iota
	NotFoundUser
	NotFoundData
	UserOrPasswordNotTrue
	UserAlreadyExists
	TokenInvalid
	TokenExpired
	NotPermission
	CaptchaValidateFail
	IllegalParam
	NotPermissionToAccess
	SubmitNotSuccess
	UpdateNotEffect = 50001 + iota
	DeleteNotEffect
	Duplicate
	VerifyAkSkFail
)

var ErrorMsg = map[def.ErrorType]string{
	NotDefinedErr:         "未知错误",
	NotFoundUser:          "无法找到用户",
	NotFoundData:          "无法找到数据",
	IllegalParam:          "非法参数",
	NotPermissionToAccess: "没有访问权限",
	UpdateNotEffect:       "更新未生效",
	DeleteNotEffect:       "删除未生效",
	UserOrPasswordNotTrue: "用户名或密码错误",
	UserAlreadyExists:     "用户名已存在",
	VerifyAkSkFail:        "验证ak sk失败",
	CaptchaValidateFail:   "验证码错误",
	TokenExpired:          "token过期",
	TokenInvalid:          "token无效",
	NotPermission:         "未授权",
	SubmitNotSuccess:      "提交失败",
	Duplicate:             "数据已存在",
}

func NewErr(err error) def.CustomErr {
	l.Warn("not defined error", zap.Error(err))
	return def.CustomErr{
		Code: NotDefinedErr,
		Msg:  err.Error(),
	}
}
func New(errorType def.ErrorType) def.CustomErr {
	if ErrorMsg[errorType] == "" {
		return def.CustomErr{
			Code: NotDefinedErr,
			Msg:  ErrorMsg[NotDefinedErr],
		}
	} else {
		return def.CustomErr{
			Code: errorType,
			Msg:  ErrorMsg[errorType],
		}
	}
}
