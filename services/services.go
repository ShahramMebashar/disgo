package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	ClusterName string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{ClusterName: env.String("DISGO_CLUSTER_NAME", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
