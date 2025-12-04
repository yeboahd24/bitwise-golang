package middleware

import (
	"net/http"

	"bitwise/internal/auth"
)

func RequireFeature(feature int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(ClaimsKey).(*auth.Claims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !auth.HasFeature(claims.FeatureMask, feature) {
				http.Error(w, "Feature not enabled", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}