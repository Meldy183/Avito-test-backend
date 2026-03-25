package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-Meldy183/pkg/apierr"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/jwt"
)

type claimsKey struct{}

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				apierr.Write(w, http.StatusUnauthorized, apierr.CodeUnauthorized, "missing authorization header")
				return
			}
			tokenStr := strings.TrimPrefix(header, "Bearer ")
			claims, err := jwt.Parse(tokenStr, secret)
			if err != nil {
				apierr.Write(w, http.StatusUnauthorized, apierr.CodeUnauthorized, "invalid token")
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey{}, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ClaimsFromCtx(ctx context.Context) *jwt.Claims {
	c, _ := ctx.Value(claimsKey{}).(*jwt.Claims)
	return c
}
