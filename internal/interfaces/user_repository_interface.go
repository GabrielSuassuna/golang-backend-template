package interfaces

import (
	"context"
	"template/internal/entity"
	"template/pkg/models"
)

type UserRepositoryInterface interface {
	models.RepositoryInterface[entity.User]
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByVerificationToken(ctx context.Context, token string) (*entity.User, error)
	FindByResetToken(ctx context.Context, token string) (*entity.User, error)
}
