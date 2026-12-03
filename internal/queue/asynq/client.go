package asynqworker

import (
	"encoding/json"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/hibiken/asynq"
)

const TaskPing = "system:ping"

type PingPayload struct {
	Message string `json:"message"`
}

func NewClient(cfg config.Config) *asynq.Client {
	return asynq.NewClient(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddress(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
	)
}

func NewPingTask(message string) (*asynq.Task, error) {
	payload, err := json.Marshal(PingPayload{Message: message})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskPing, payload, asynq.Queue("default")), nil
}
