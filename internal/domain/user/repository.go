package user

import (
	"context"
)

type Repository interface {
	AddUser(ctx context.Context, phone, password string) (int64, error)
	FindOneByMobile(ctx context.Context, mobile string) (*User, error)
	FindOneById(ctx context.Context, id int64) (*User, error)
}
