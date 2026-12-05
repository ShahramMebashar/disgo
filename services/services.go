package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds application-wide dependencies.
type Services struct {
	ClusterName string
}

// New builds Services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	return Services{ClusterName: env.String("DISGO_CLUSTER_NAME", "")}
}

// From returns the Services bound to ctx.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
