package health

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Repository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewRepository(db *gorm.DB, redisClient *redis.Client) *Repository {
	return &Repository{db: db, redis: redisClient}
}

func (r *Repository) DatabaseOK(ctx context.Context) bool {
	if r.db == nil {
		return false
	}
	sqlDB, err := r.db.DB()
	if err != nil {
		return false
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return sqlDB.QueryRowContext(checkCtx, "SELECT 1").Scan(new(int)) == nil
}

func (r *Repository) RedisOK(ctx context.Context) bool {
	if r.redis == nil {
		return false
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return r.redis.Ping(checkCtx).Err() == nil
}
