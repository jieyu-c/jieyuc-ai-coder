package user

import (
	"context"

	"github.com/jieyu-c/jieyuc-ai-coder/common/errors"
	domain "github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
)

func (s *UserService) Login(ctx context.Context, mobile, password string) (*domain.LoginResponse, error) {
	// 校验手机号和密码是否为空
	if mobile == "" || password == "" {
		return nil, errors.ErrParamError
	}

	user, err := s.repo.FindOneByMobile(ctx, mobile)
	if err != nil {
		return nil, err
	}

	// 用户不存在
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	// 验证密码
	if user.Password != domain.Md5Password(password) {
		return nil, errors.ErrAuthError
	}

	// 生成token
	token := domain.GenerateToken(user)

	// 登录成功，返回用户
	return &domain.LoginResponse{
		Token: token,
		UserInfo: &domain.UserInfo{
			Id:       user.Id,
			Username: user.Username,
			Mobile:   user.Mobile,
			Avatar:   user.Avatar,
		},
	}, nil
}
