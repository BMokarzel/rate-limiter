package rate_limiter_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	rate_limiter "github.com/BMokarzel/rate-limiter"
	pkg_redis "github.com/BMokarzel/rate-limiter/pkg/agents/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRateLimiter(t *testing.T) {
	ctx := context.Background()
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})

	defer redisClient.FlushDB(ctx)

	os.Setenv("TIME_RANGE_OF_REQUESTS", "2s")
	os.Setenv("MAX_NUMBER_OF_REQUESTS", "1")

	os.Setenv("BLOCK_TIME_RANGE_OF_REQUESTS", "2s")
	os.Setenv("TOKEN_TIME_RANGE_OF_REQUESTS", "2s")
	os.Setenv("TOKEN_MAX_NUMBER_OF_REQUESTS", "1")
	os.Setenv("TOKEN_DURATION", "4s")

	agent := pkg_redis.New(redisClient)
	rt := rate_limiter.New(agent)

	handler := rt.Check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	ip := "127.0.0.1:8080"

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = ip

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = ip

	rec := httptest.NewRecorder()

	for i := 0; i < 3; i++ {
		switch {
		case i == 0:
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
		case i == 1:
			time.Sleep(1 * time.Second)
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusTooManyRequests, rec.Code)
		}
	}

	time.Sleep(2 * time.Second)

	token := "123456"

	err := agent.InsertToken(ctx, token)
	if err != nil {
		t.Errorf("Error to insert token. Error: %s", err)
		return
	}

	req.Header.Add("API_KEY", token)

	for i := 0; i < 5; i++ {
		switch {
		case i == 0:
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)
		case i == 1:
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusTooManyRequests, rec.Code)
		case i == 3:
			time.Sleep(2 * time.Second)
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusOK, rec.Code)

		case i == 4:
			time.Sleep(3 * time.Second)
			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusNotFound, rec.Code)
		}
	}
}
