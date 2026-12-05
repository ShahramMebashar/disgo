//go:build !disgotest

package routes

import "go.laravel.com/routing"

func registerTestAPI(*routing.Router) {}
