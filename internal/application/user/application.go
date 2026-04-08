package user

import (
	"context"

	domain "github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
	repo "github.com/jieyu-c/jieyuc-ai-coder/internal/infrastructure/repository/user"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/cache"
)

type UserService struct {
	repo   domain.Repository
	logger logx.Logger
}

func NewUserService(dataSource string, redis cache.CacheConf) *UserService {
	return &UserService{
		repo:   repo.NewUserRepository(dataSource, redis),
		logger: logx.WithContext(context.Background()),
	}
}
