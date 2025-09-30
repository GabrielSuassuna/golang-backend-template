package usecase

import (
	"context"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"template/internal/dto"
	"template/internal/interfaces"
	"time"
)

type AuthUseCase struct {
	UserRepository interfaces.UserRepositoryInterface
}

func NewAuthUseCase(userRepository interfaces.UserRepositoryInterface) *AuthUseCase {
	return &AuthUseCase{
		UserRepository: userRepository,
	}
}

func createToken(id string) (string, error) {
	secretKey := []byte("secret")

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": id,
			"iat": time.Now().Unix(),
			"exp": time.Now().Add(time.Hour * 24).Unix(),
		},
	)

	tokenString, err := token.SignedString(secretKey)

	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (l *AuthUseCase) Login(ctx context.Context, loginInputDTO *dto.LoginInputDTO) (*dto.LoginOutputDTO, error) {
	user, err := l.UserRepository.FindByEmail(ctx, loginInputDTO.Email)

	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	err = user.ComparePassword(loginInputDTO.Password)

	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := createToken(user.ID.String())

	if err != nil {
		return nil, err
	}

	return &dto.LoginOutputDTO{
		Token: token,
		User: dto.UserOutputDTO{
			ID:    user.ID.String(),
			Name:  user.Name,
			Email: user.Email,
		},
	}, nil
}
