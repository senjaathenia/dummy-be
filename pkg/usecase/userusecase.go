package usecase

import (
	"be-dummy/domains"
	"be-dummy/pkg/repository"
	"context"
)

type UserUsecase struct {
	repo *repository.GenericRepository[domains.User]
}

func NewUserUsecase(repo *repository.GenericRepository[domains.User]) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (u *UserUsecase) GetAllUsers(ctx context.Context) ([]domains.User, error) {
	var users []domains.User
	err := u.repo.FindAll(ctx, &users)
	return users, err
}

func (u *UserUsecase) CreateUser(ctx context.Context, user *domains.User) error {
	return u.repo.Create(ctx, user)
}
func (uc *UserUsecase) GetUserByID(ctx context.Context, id uint) (*domains.User, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UserUsecase) UpdateUser(ctx context.Context, user *domains.User) error {
	return uc.repo.Update(ctx, user)
}

func (uc *UserUsecase) DeleteUser(ctx context.Context, id uint) error {
	return uc.repo.Delete(ctx, id)
}