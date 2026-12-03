package asynqworker

import (
	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/hibiken/asynq"
)

func NewServer(cfg config.Config) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddress(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
		asynq.Config{
			Concurrency: cfg.Asynq.Concurrency,
			Queues: map[string]int{
				cfg.Asynq.QueueName: 10,
				"default":           1,
			},
		},
	)
}

func NewScheduler(cfg config.Config) *asynq.Scheduler {
	return asynq.NewScheduler(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddress(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
		nil,
	)
}
