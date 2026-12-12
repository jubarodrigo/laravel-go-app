package routes

import (
	"app/handlers/users"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/health", version)

	route.Prefix("/users").Group(func(route *routing.Router) {
		route.Get("/", users.List)
		//route.Get("/{user_id}", users.GetUser)
		//route.Post("/", users.Save)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel-gp-app": "health"})
}
