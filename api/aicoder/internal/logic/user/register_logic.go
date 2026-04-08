// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"

	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/svc"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.RegisterResponse, err error) {
	user, err := l.svcCtx.UserService.Register(l.ctx, req.Phone, req.Password)
	if err != nil {
		return nil, err
	}
	return &types.RegisterResponse{
		Username: user.Username,
		Phone:    user.Phone,
	}, nil
}
