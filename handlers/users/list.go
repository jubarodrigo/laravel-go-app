package users

import (
	usersDomain "app/domain/users"

	"go.laravel.com/web"
)

func List(r *web.Request) *web.Response {
	users, err := usersDomain.List(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
