package user

import (
	"context"

	"github.com/jieyu-c/jieyuc-ai-coder/common/errors"
	"github.com/jieyu-c/jieyuc-ai-coder/common/utils"
	domain "github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
)

func (u *UserService) GetUserInfo(ctx context.Context) (resp *domain.GetUserInfoResponse, err error) {
	userID := utils.GetUserID(ctx)
	u.logger.Infof("GetUserInfo, userID: %d", userID)
	if userID == -1 || userID == 0 {
		return nil, errors.ErrAuthError
	}

	user, err := u.repo.FindOneById(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}
	resp = &domain.GetUserInfoResponse{
		UserId:   user.Id,
		Username: user.Username,
		Email:    user.Email,
		Status:   user.Status,
		Phone:    user.Mobile,
		Avatar:   user.Avatar,
	}
	return
}
