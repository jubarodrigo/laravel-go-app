package users

import (
	"app/models"
	"context"

	"go.laravel.com/hash"
	"go.laravel.com/model"
)

func Save(ctx context.Context, user models.User) (models.User, error) {
	hashedPassword, err := hash.Make(ctx, user.Password)
	if err != nil {
		return user, err
	}

	user = models.User{Name: user.Name, Password: hashedPassword, Email: user.Email}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}

	return user, nil
}
