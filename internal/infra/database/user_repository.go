package database

import (
	"context"
	"template/internal/entity"
	"template/pkg/models"
)

type UserRepository struct {
	models.RepositoryModel[entity.User]
}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (u *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User

	result := u.GetClient(ctx).Where("email = ?", email).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (u *UserRepository) FindByVerificationToken(ctx context.Context, token string) (*entity.User, error) {
	var user entity.User

	result := u.GetClient(ctx).Where("verification_token = ? AND active = false", token).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil

}

func (u *UserRepository) FindByResetToken(ctx context.Context, token string) (*entity.User, error) {
	var user entity.User

	result := u.GetClient(ctx).Where("reset_token = ?", token).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil

}
