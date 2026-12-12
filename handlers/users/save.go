package users

import (
	usersDomain "app/domain/users"
	"app/models"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UserSignUpForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *UserSignUpForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)

}

func Save(r *web.Request) *web.Response {
	form, err := r.Validate[UserSignUpForm]()
	if err != nil {
		return web.Fail(err)
	}

	newUser := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: form.Password,
	}

	response, err := usersDomain.Save(r.Context(), newUser)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(response)
}
