// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"

	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/svc"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	response, err := l.svcCtx.UserService.Login(l.ctx, req.Phone, req.Password)
	if err != nil {
		return nil, err
	}
	return &types.LoginResponse{
		Token: response.Token,
	}, nil
}
