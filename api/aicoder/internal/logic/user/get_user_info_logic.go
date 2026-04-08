// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"

	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/svc"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserInfoLogic) GetUserInfo() (resp *types.GetUserInfoResponse, err error) {
	serverResp, err := l.svcCtx.UserService.GetUserInfo(l.ctx)
	if err != nil {
		return
	}
	resp = &types.GetUserInfoResponse{
		UserId:   serverResp.UserId,
		Username: serverResp.Username,
		Email:    serverResp.Email,
		Status:   serverResp.Status,
		Phone:    serverResp.Phone,
		Avatar:   serverResp.Avatar,
	}
	return resp, nil
}
