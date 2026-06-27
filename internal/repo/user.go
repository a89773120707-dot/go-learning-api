package repo

import "myapp/internal/model"

type UserRepo struct{}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (u *UserRepo) FindAll() ([]model.User, error) {
	return []model.User{
		{Name: "Anton", Email: "aaaa@bk.ru"},
		{Name: "Anton1", Email: "aaaa1@bk.ru"},
		{Name: "Anton2", Email: "aaaa2@bk.ru"},
		{Name: "Anton3", Email: "aaaa3@bk.ru"},
	}, nil
}
