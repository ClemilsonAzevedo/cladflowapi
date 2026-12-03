package throttle

import (
	"context"
	stderrors "errors"
	"time"

	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
	"github.com/redis/go-redis/v9"
)

// LoginThrottler implementa rate limit de tentativas de login por chave
// (tipicamente "email|ip"). Sliding window via INCR + EXPIRE em Redis.
//
// Comportamento:
//   - Check: se contador >= max, devolve ErrLoginThrottled + retryAfter (TTL).
//   - RegisterFailure: INCR + (na primeira) define EXPIRE para a janela.
//   - Reset: DEL — chamar em sucesso.
//
// Se Redis estiver indisponível, falha em modo "fail-open" (deixa passar)
// para não bloquear todos os logins por um problema de infra.
type LoginThrottler struct {
	redis  *redis.Client
	max    int
	window time.Duration
}

// NewLoginThrottler. Se redis for nil, devolve um throttler no-op (útil em
// dev sem Redis).
func NewLoginThrottler(redisClient *redis.Client, maxAttempts int, window time.Duration) ports.LoginThrottler {
	if redisClient == nil {
		return &noopThrottler{}
	}
	return &LoginThrottler{
		redis:  redisClient,
		max:    maxAttempts,
		window: window,
	}
}

func (t *LoginThrottler) Check(ctx context.Context, key string) (time.Duration, error) {
	cnt, err := t.redis.Get(ctx, redisKey(key)).Int()
	if err != nil {
		if stderrors.Is(err, redis.Nil) {
			return 0, nil
		}
		// fail-open: log poderia ser feito no caller
		return 0, nil
	}
	if cnt < t.max {
		return 0, nil
	}
	ttl, err := t.redis.TTL(ctx, redisKey(key)).Result()
	if err != nil || ttl < 0 {
		ttl = t.window
	}
	return ttl, autherrors.ErrLoginThrottled
}

func (t *LoginThrottler) RegisterFailure(ctx context.Context, key string) error {
	pipe := t.redis.Pipeline()
	incr := pipe.Incr(ctx, redisKey(key))
	pipe.Expire(ctx, redisKey(key), t.window)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}
	_ = incr // valor ignorado intencionalmente; o Check decide
	return nil
}

func (t *LoginThrottler) Reset(ctx context.Context, key string) error {
	return t.redis.Del(ctx, redisKey(key)).Err()
}

func redisKey(key string) string {
	return "auth:login_throttle:" + key
}

// noopThrottler é usado quando Redis não está disponível.
type noopThrottler struct{}

func (n *noopThrottler) Check(_ context.Context, _ string) (time.Duration, error) {
	return 0, nil
}

func (n *noopThrottler) RegisterFailure(_ context.Context, _ string) error { return nil }
func (n *noopThrottler) Reset(_ context.Context, _ string) error           { return nil }
