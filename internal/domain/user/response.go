package user

type UserInfo struct {
	Id       int64  `json:"id"`
	Username string `json:"username"`
	Mobile   string `json:"mobile"`
	Avatar   string `json:"avatar"`
}

type LoginResponse struct {
	Token    string    `json:"token"`
	UserInfo *UserInfo `json:"user_info"`
}

type RegisterResponse struct {
	Username string `json:"username"`
	Phone    string `json:"phone"`
	UserId   int64  `json:"user_id"`
}

type GetUserInfoResponse struct {
	UserId   int64  `json:"user_id"`
	Phone    string `json:"phone"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
	Email    string `json:"email"`
	Status   int64  `json:"status"`
}
