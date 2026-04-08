package handler

import (
	"net/http"

	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/logic/user"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/svc"
	"github.com/jieyu-c/jieyuc-ai-coder/api/aicoder/internal/types"
	rest "github.com/jieyu-c/jieyuc-common/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := user.NewRegisterLogic(r.Context(), svcCtx)
		resp, err := l.Register(&req)
		rest.Response(w, resp, err)

	}
}
