package users

import (
	"app/models"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type newUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" `
	Password string `json:"password"`
}
func (f *newUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,rule.Required,rule.Max(25)),
		rule.Field(&f.Email,rule.Required,rule.Email,rule.Unique("users","email"),rule.Max(50)),
		rule.Field(&f.Password,rule.Required,rule.Min(8),rule.Max(25)),
	);
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Paginate(r,r.Page(15))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(users)
}

func Store(r *web.Request) *web.Response{
	form,err := r.Validate[newUser]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name: form.Name,
		Email: form.Email,
		Password: form.Password,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

