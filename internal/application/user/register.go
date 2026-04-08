package user

import (
	"context"
	"errors"

	errs "github.com/jieyu-c/jieyuc-ai-coder/common/errors"
	domain "github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
)

func (u *UserService) Register(ctx context.Context, phone, password string) (resp *domain.RegisterResponse, err error) {
	// 注册逻辑
	user, err := u.repo.FindOneByMobile(ctx, phone)
	if err != nil && !errors.Is(err, errs.ErrUserNotFound) {
		return nil, err
	}
	// 用户已存在
	if user != nil {
		return nil, errs.ErrUserExist
	}

	// 校验密码长度
	if len(password) < 6 {
		return nil, errs.ErrParamError
	}
	// 注册用户
	var id int64
	if id, err = u.repo.AddUser(ctx, phone, password); err != nil {
		return nil, err
	}

	return &domain.RegisterResponse{
		UserId: id,
		// 用户名默认手机号
		Username: phone,
		Phone:    phone,
	}, nil

}
