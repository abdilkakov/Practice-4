package usecase

import (
	"fmt"

	"golang/internal/repository"
	"golang/pkg/modules"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (u *UserUsecase) GetUsers() ([]modules.User, error) {
	return u.repo.GetUsers()
}

func (u *UserUsecase) GetUserByID(id int) (*modules.User, error) {
	return u.repo.GetUserByID(id)
}

func (u *UserUsecase) CreateUser(req modules.CreateUserRequest) (int, error) {
	if req.Name == "" || req.Email == "" {
		return 0, fmt.Errorf("name and email are required")
	}
	return u.repo.CreateUser(req)
}

func (u *UserUsecase) UpdateUser(id int, req modules.UpdateUserRequest) error {
	return u.repo.UpdateUser(id, req)
}

func (u *UserUsecase) DeleteUser(id int) (int64, error) {
	return u.repo.DeleteUser(id)
}
