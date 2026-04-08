// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/config"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/middleware"
	"github.com/jieyu-c/jieyuc-ai-coder/internal/application/user"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config      config.Config
	UserService *user.UserService
	Auth        rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:      c,
		Auth:        middleware.NewAuthMiddleware().Handle,
		UserService: user.NewUserService(c.DataSource, c.Redis),
	}
}
