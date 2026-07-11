package config

import(
	"context"
	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

var Ctx = context.Background()

func ConnectRedis() error {

	Redis = redis.NewClient(
		&redis.Options{
			Addr: mustGetEnv("REDIS_ADDR"),
		},
	)

	return Redis.Ping(Ctx).Err()
}