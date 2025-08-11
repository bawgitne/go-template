package service

import "github.com/bawgitne/TranslayExten/internal/repo"

type UserService struct {
	UserRepository *repo.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		UserRepository: repo.NewUserRepository(),
	}
}

func (us *UserService) GetUserInfo() string {
	return us.UserRepository.GetUserInfo()
}