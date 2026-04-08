package user

import (
	"context"

	domain "github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
	models "github.com/jieyu-c/jieyuc-ai-coder/internal/model/user"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ domain.Repository = (*UserRepository)(nil)

type UserRepository struct {
	userModel models.UserModel
}

func NewUserRepository(datasource string, cacheConf cache.CacheConf) *UserRepository {
	return &UserRepository{
		userModel: models.NewUserModel(sqlx.NewMysql(datasource), cacheConf),
	}
}

func (u *UserRepository) AddUser(ctx context.Context, phone, password string) (int64, error) {
	res, err := u.userModel.Insert(ctx, &models.User{
		// 用户名默认手机号
		Username: phone,
		Mobile:   phone,
		Password: domain.Md5Password(password),
	})
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (u *UserRepository) FindOneByMobile(ctx context.Context, mobile string) (*domain.User, error) {
	user, err := u.userModel.FindOneByMobile(ctx, mobile)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	} else {
		return toDomainUser(user), nil
	}
}

func (u *UserRepository) FindOneById(ctx context.Context, id int64) (*domain.User, error) {
	user, err := u.userModel.FindOne(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, nil
	} else {
		return toDomainUser(user), nil
	}
}

func toDomainUser(user *models.User) *domain.User {
	if user == nil {
		return nil
	}
	return &domain.User{
		Username: user.Username,
		Mobile:   user.Mobile,
		Status:   user.Status,
		Avatar:   user.Avatar,
		Nickname: user.Nickname,
		Email:    user.Email,
		Id:       user.Id,
		Password: user.Password,
	}
}
