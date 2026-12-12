package users

import (
	"app/models"
	"context"

	"go.laravel.com/model"
)

func List(ctx context.Context) ([]models.User, error) {
	return model.Query[models.User]().Get(ctx)
}
