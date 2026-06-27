package service

import (
	"myapp/internal/model"
)

type UserFinder interface {
	FindAll() ([]model.User, error)
}
type UserService struct {
	repo UserFinder
}

func NewUserService(r UserFinder) *UserService {
	return &UserService{
		repo: r,
	}
}

func (s *UserService) List() ([]model.User, error) {
	return s.repo.FindAll()
}
