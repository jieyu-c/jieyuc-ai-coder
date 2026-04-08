package user

import (
	"time"
)

type User struct {
	Id        int64
	Username  string    // 用户名
	Password  string    // 密码
	Nickname  string    // 昵称
	Avatar    string    // 头像
	Email     string    // 邮箱
	Mobile    string    // 手机号
	Status    int64     // 状态：0-禁用，1-启用
	CreatedAt time.Time // 创建时间
	UpdatedAt time.Time // 更新时间
	DeletedAt time.Time // 删除时间
}
