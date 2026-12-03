package usecase

import (
	"context"
	"time"

	healthentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/ports"
	"github.com/hibiken/asynq"
)

type Metadata struct {
	Service string
	Env     string
	Version string
}

type UseCase struct {
	metadata    Metadata
	repository  ports.Repository
	asynqClient *asynq.Client
}

func New(metadata Metadata, repository ports.Repository, asynqClient *asynq.Client) *UseCase {
	return &UseCase{
		metadata:    metadata,
		repository:  repository,
		asynqClient: asynqClient,
	}
}

func (u *UseCase) Execute(ctx context.Context) healthentity.Status {
	postgresOK := u.repository.DatabaseOK(ctx)
	redisOK := u.repository.RedisOK(ctx)
	asynqOK := u.asynqClient != nil && redisOK
	status := "ok"
	if !postgresOK || !redisOK {
		status = "degraded"
	}

	return healthentity.Status{
		Status:  status,
		Service: u.metadata.Service,
		Env:     u.metadata.Env,
		Version: u.metadata.Version,
		Time:    time.Now().UTC(),
		Stack: map[string]any{
			"fiber":    true,
			"postgres": postgresOK,
			"redis":    redisOK,
			"asynq":    asynqOK,
			"jwt":      true,
			"argon2":   true,
			"viper":    true,
			"zap":      true,
			"migrate":  true,
			"swaggo":   true,
		},
	}
}
