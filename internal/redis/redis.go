package redis

import (
	"context"
	"errors"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	goredis "github.com/redis/go-redis/v9"
)

func New(cfg config.Config) (*goredis.Client, error) {
	client := goredis.NewClient(
		&goredis.Options{
			Addr:     cfg.RedisAddress(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
	)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, errors.Join(errors.New("connect redis"), err)
	}

	return client, nil
}
