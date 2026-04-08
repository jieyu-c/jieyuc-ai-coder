package handler

import (
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/logic/user"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/svc"
	rest "github.com/jieyu-c/jieyuc-common/types"
	"net/http"
)

func GetUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		l := user.NewGetUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.GetUserInfo()
		rest.Response(w, resp, err)

	}
}
