package rate_limiter

import (
	"context"
	"net/http"

	"github.com/BMokarzel/rate-limiter/pkg/errors"
)

type RateLimiter struct {
	Agent RateLimiterInterface
}

type RateLimiterInterface interface {
	ValidateIp(ctx context.Context, ip string) error
	ValidateToken(ctx context.Context, token string) error
	InsertToken(ctx context.Context, token string) error
}

func New(agent RateLimiterInterface) *RateLimiter {
	return &RateLimiter{
		Agent: agent,
	}
}

func (rt *RateLimiter) Check(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		token := r.Header.Get("API_KEY")

		ip := r.RemoteAddr

		if token == "" {
			err := rt.Agent.ValidateIp(ctx, ip)
			if err != nil {
				if errors.IsTooManyRequestsError(err) {
					w.WriteHeader(http.StatusTooManyRequests)
					w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
					return
				}
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal server error"))
				return
			}

			next.ServeHTTP(w, r)
			return
		}

		err := rt.Agent.ValidateToken(ctx, token)
		if err != nil {
			if errors.IsTooManyRequestsError(err) {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("invalid or expired token"))
			} else if errors.IsNotFoundError(err) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte("invalid or expired token"))
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal server error"))
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
