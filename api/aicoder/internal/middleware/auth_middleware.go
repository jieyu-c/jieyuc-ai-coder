// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package middleware

import (
	"net/http"
	"strings"

	"github.com/jieyu-c/jieyuc-ai-coder/common/utils"
	"github.com/jieyu-c/jieyuc-ai-coder/internal/domain/user"
)

const (
	AuthHeader = "Authorization"
	AuthPrefix = "Bearer "
)

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get(AuthHeader)
		if auth == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if !strings.HasPrefix(auth, AuthPrefix) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		token := auth[len(AuthPrefix):]
		chaim, err := user.VerifyToken(token)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if chaim.ID == 0 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next(w, r.WithContext(utils.SetUserID(r.Context(), chaim.ID)))
	}
}
