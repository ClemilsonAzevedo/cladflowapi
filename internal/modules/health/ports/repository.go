package ports

import "context"

type Repository interface {
	DatabaseOK(ctx context.Context) bool
	RedisOK(ctx context.Context) bool
}
