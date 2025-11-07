package pkg_redis

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/BMokarzel/rate-limiter/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RedisAgent struct {
	Redis *redis.Client
}

func New(redis *redis.Client) *RedisAgent {
	return &RedisAgent{
		Redis: redis,
	}
}

const slidingLua = `
local key = KEYS[1]
local blockKey = KEYS[2]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local blockTTL = tonumber(ARGV[4])

if redis.call("EXISTS", blockKey) == 1 then
    local ttl = redis.call("PTTL", blockKey)
    return {2, ttl}
end

redis.call("ZREMRANGEBYSCORE", key, 0, now - window)

local count = redis.call("ZCARD", key)

if count < limit then
    redis.call("ZADD", key, now, tostring(now))
    redis.call("PEXPIRE", key, window)
    return {1, limit - (count + 1), blockTTL}
else
    redis.call("SET", blockKey, 1, "PX", blockTTL)
    return {0, 0, blockTTL}
end
`

const slidingLuaToken = `
local tokenKey = KEYS[1]
local rlKey = KEYS[2]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])

if redis.call("EXISTS", tokenKey) == 0 then
    return {2, 0}
end

redis.call("ZREMRANGEBYSCORE", rlKey, 0, now - window)

local count = redis.call("ZCARD", rlKey)

if count < limit then
    redis.call("ZADD", rlKey, now, tostring(now))
    redis.call("PEXPIRE", rlKey, window)
    return {1, limit - (count + 1)}
else
    return {0, 0}
end

`

func (r *RedisAgent) InsertToken(ctx context.Context, token string) error {
	now := time.Now().Unix()
	duration := os.Getenv("TOKEN_DURATION")

	durationTime, err := time.ParseDuration(duration)
	if err != nil {
		fmt.Printf("Error to parse time range of requests. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	key := fmt.Sprintf("token:%s", token)

	err = r.Redis.ZAdd(ctx, key, redis.Z{
		Score:  float64(now),
		Member: now,
	}).Err()
	if err != nil {
		return err
	}

	err = r.Redis.PExpire(ctx, key, durationTime).Err()
	if err != nil {
		return err
	}

	return nil
}

/*
func (r *RedisAgent) ValidateIp(ctx context.Context, ip string) error {
	duration := os.Getenv("TIME_RANGE_OF_REQUESTS")

	durationTime, err := time.ParseDuration(duration)
	if err != nil {
		fmt.Printf("Error to parse time range of requests. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	blockDuration := os.Getenv("BLOCK_TIME_RANGE_OF_REQUESTS")

	blockDurationTime, err := time.ParseDuration(blockDuration)
	if err != nil {
		fmt.Printf("Error to parse time range of requests. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	max := os.Getenv("MAX_NUMBER_OF_REQUESTS")
	maxInt, err := strconv.Atoi(max)
	if err != nil {
		fmt.Printf("Error to convert max number of requests to integer. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	key := fmt.Sprintf("rl:%s", ip)
	blockedKey := fmt.Sprintf("blocked:%s", ip)

	nowStr := strconv.FormatInt(time.Now().UnixNano()/int64(time.Millisecond), 10)
	windowStr := strconv.FormatInt(durationTime.Milliseconds(), 10)
	maxStr := strconv.Itoa(maxInt)
	blockTTLStr := strconv.FormatInt(blockDurationTime.Milliseconds(), 10)

	res, err := r.Redis.Eval(ctx, slidingLua,
		[]string{key, blockedKey},
		nowStr, windowStr, maxStr, blockTTLStr,
	).Result()
	if err != nil {
		fmt.Printf("Error to get redis data. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	arr, ok := res.([]interface{})
	if !ok || len(arr) == 0 {
		return fmt.Errorf("Error to get redis response. Error: %s", err)
	}

	status := int64(arr[0].(int64))
	if status == 1 {
		return nil // permitido
	}
	return errors.NewTooManyRequestsError()
}
*/

func (r *RedisAgent) ValidateIp(ctx context.Context, ip string) error {
	duration := os.Getenv("TIME_RANGE_OF_REQUESTS")
	durationTime, err := time.ParseDuration(duration)
	if err != nil {
		fmt.Printf("Error to parse time range of requests. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	max := os.Getenv("MAX_NUMBER_OF_REQUESTS")
	maxInt, err := strconv.Atoi(max)
	if err != nil {
		fmt.Printf("Error to convert max number of requests to integer. Error: %s\n", err)
		return errors.New("")
	}

	key := "rl:" + ip
	blockedKey := "blocked:" + ip
	nowMs := time.Now().UnixNano() / int64(time.Millisecond)

	res, err := r.Redis.Eval(ctx, slidingLua, []string{key, blockedKey},
		nowMs, durationTime.Milliseconds(), maxInt, durationTime.Milliseconds()).Result()
	if err != nil {
		fmt.Printf("\nError to get redis data. Error: %s\n", err)
		return errors.New("")
	}

	arr, ok := res.([]interface{})
	if !ok || len(arr) == 0 {
		return fmt.Errorf("Error to get redis response. Error: %s", err)
	}

	status := int64(arr[0].(int64))
	if status == 1 {
		return nil
	} else {
		return errors.NewTooManyRequestsError()
	}
}

func (r *RedisAgent) ValidateToken(ctx context.Context, token string) error {

	duration := os.Getenv("TOKEN_TIME_RANGE_OF_REQUESTS")

	durationTime, err := time.ParseDuration(duration)
	if err != nil {
		fmt.Printf("Error to parse time range of requests. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	max := os.Getenv("TOKEN_MAX_NUMBER_OF_REQUESTS")

	maxInt, err := strconv.Atoi(max)
	if err != nil {
		fmt.Printf("Error to convert max number of rquests to integer. Error: %s\n", err)
		return errors.New("")
	}

	tokenKey := fmt.Sprintf("token:%s", token)
	rlKey := fmt.Sprintf("rl:%s", token)
	nowMs := time.Now().UnixNano() / int64(time.Millisecond)

	res, err := r.Redis.Eval(ctx, slidingLuaToken, []string{tokenKey, rlKey},
		nowMs, durationTime.Milliseconds(), maxInt).Result()
	if err != nil {
		fmt.Printf("\nError to get redis data. Error: %s\n", err)
		return errors.NewInternalServerError()
	}

	arr, ok := res.([]interface{})
	if !ok || len(arr) == 0 {
		return fmt.Errorf("Error to get redis response. Error: %s", err)
	}

	allowedNum := int64(arr[0].(int64))
	if allowedNum == 1 {
		return nil
	} else if allowedNum == 2 {
		return errors.NewNotFoundError()
	} else {
		return errors.NewTooManyRequestsError()
	}
}
