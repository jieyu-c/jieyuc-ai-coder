package errors

import (
	"errors"
)

var (
	ErrAuthError    = errors.New("登录过期， 请登录后再试")
	ErrUserNotFound = errors.New("用户不存在")
	ErrParamError   = errors.New("参数错误")
	ErrUserExist    = errors.New("用户已存在")
)
