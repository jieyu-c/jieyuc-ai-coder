package utils

import (
	"context"
)

type ContextKey string

const (
	ContextKeyUserID ContextKey = "user_id"
)

func SetUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, ContextKeyUserID, userID)
}

func GetUserID(ctx context.Context) int64 {
	if val := ctx.Value(ContextKeyUserID); val != nil {
		if userID, ok := val.(int64); ok {
			return userID
		}
	}
	// 未设置用户ID
	return -1
}
