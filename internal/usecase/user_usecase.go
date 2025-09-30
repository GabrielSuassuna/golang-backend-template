package usecase

import (
	"context"
	"github.com/go-playground/validator/v10"
	"math"
	"template/internal/dto"
	"template/internal/entity"
	"template/internal/interfaces"
	"template/pkg/models"
)

type UserUseCase struct {
	UserRepository interfaces.UserRepositoryInterface
	Validate       *validator.Validate
	MailUseCase    *MailUseCase
}

func NewUserUseCase(
	userRepository interfaces.UserRepositoryInterface,
	validate *validator.Validate,
	mailUseCase *MailUseCase,
) *UserUseCase {
	return &UserUseCase{
		UserRepository: userRepository,
		Validate:       validate,
		MailUseCase:    mailUseCase,
	}
}

func (u *UserUseCase) FindByID(ctx context.Context, id string) (*dto.UserOutputDTO, error) {
	user, err := u.UserRepository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	return &dto.UserOutputDTO{
		ID:    user.ID.String(),
		CPF:   user.CPF,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (u *UserUseCase) Create(ctx context.Context, createUserInputDTO *dto.CreateUserInputDTO) (*dto.MessageOutputDTO, error) {
	err := u.Validate.Struct(createUserInputDTO)

	if err != nil {
		return nil, err
	}

	user, err := entity.NewUser(
		createUserInputDTO.CPF,
		createUserInputDTO.Email,
		createUserInputDTO.Password,
		createUserInputDTO.Name,
	)

	if err != nil {
		return nil, err
	}

	err = u.UserRepository.Create(ctx, user)

	if err != nil {
		return nil, err
	}

	err = u.MailUseCase.SendCreateUserMail(user)

	if err != nil {
		return nil, err
	}

	return &dto.MessageOutputDTO{
		Message: "Um e-mail de confirmação foi enviado para o endereço de e-mail fornecido.",
	}, nil
}

func (u *UserUseCase) Update(ctx context.Context, userID string, updateUserInputDTO *dto.UpdateUserInputDTO) (*dto.UserOutputDTO, error) {
	err := u.Validate.Struct(updateUserInputDTO)

	if err != nil {
		return nil, err
	}

	user, err := u.UserRepository.FindByID(ctx, userID)

	if err != nil {
		return nil, err
	}

	if updateUserInputDTO.CPF != nil {
		user.CPF = *updateUserInputDTO.CPF
		user.RemoveSpecialCharactersFromCPF()
	}

	if updateUserInputDTO.Email != nil {
		user.Email = *updateUserInputDTO.Email
	}

	if updateUserInputDTO.Name != nil {
		user.Name = *updateUserInputDTO.Name
	}

	if updateUserInputDTO.Password != nil {
		user.Password = *updateUserInputDTO.Password
		err = user.HashPassword()

		if err != nil {
			return nil, err
		}
	}

	err = u.UserRepository.Save(ctx, user)

	if err != nil {
		return nil, err
	}

	return &dto.UserOutputDTO{
		ID:    user.ID.String(),
		CPF:   user.CPF,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (u *UserUseCase) VerifyToken(ctx context.Context, token string) error {
	user, err := u.UserRepository.FindByVerificationToken(ctx, token)

	if err != nil {
		return err
	}

	user.Active = true

	err = u.UserRepository.Save(ctx, user)

	if err != nil {
		return err
	}

	return nil
}

func (u *UserUseCase) GenerateResetToken(ctx context.Context, generateResetTokenInputDTO *dto.GenerateResetTokenInputDTO) (*dto.MessageOutputDTO, error) {
	user, err := u.UserRepository.FindByEmail(ctx, generateResetTokenInputDTO.Email)

	if err != nil {
		return nil, err
	}

	err = user.GenerateResetToken()

	if err != nil {
		return nil, err
	}

	err = u.UserRepository.Save(ctx, user)

	if err != nil {
		return nil, err
	}

	err = u.MailUseCase.SendResetPasswordUserMail(user)

	if err != nil {
		return nil, err
	}

	return &dto.MessageOutputDTO{
		Message: "Um e-mail de recuperação de senha foi enviado para o endereço de e-mail fornecido.",
	}, nil
}

func (u *UserUseCase) ResetPassword(ctx context.Context, resetPasswordInputDTO *dto.ResetPasswordInputDTO) (*dto.MessageOutputDTO, error) {
	err := u.Validate.Struct(resetPasswordInputDTO)

	if err != nil {
		return nil, err
	}

	user, err := u.UserRepository.FindByResetToken(ctx, resetPasswordInputDTO.Token)

	if err != nil {
		return nil, err
	}

	user.Password = resetPasswordInputDTO.Password

	err = user.HashPassword()

	if err != nil {
		return nil, err
	}

	err = u.UserRepository.Save(ctx, user)

	if err != nil {
		return nil, err
	}

	return &dto.MessageOutputDTO{
		Message: "Senha alterada com sucesso.",
	}, nil
}

func (u *UserUseCase) Find(ctx context.Context, page, pageSize int, inputDTO *dto.FindUsersInputDTO) (*dto.FindUsersOutputDTO, error) {
	filter := entity.User{}

	if inputDTO != nil {
		if inputDTO.CPF != nil {
			filter.CPF = *inputDTO.CPF
		}

		if inputDTO.Email != nil {
			filter.Email = *inputDTO.Email
		}

		if inputDTO.Name != nil {
			filter.Name = *inputDTO.Name
		}
	}

	users, total, err := u.UserRepository.Find(ctx, page, pageSize, filter)

	if err != nil {
		return nil, err
	}

	var usersDTO []*dto.UserOutputDTO

	for _, user := range users {
		usersDTO = append(usersDTO, &dto.UserOutputDTO{
			ID:    user.ID.String(),
			CPF:   user.CPF,
			Email: user.Email,
			Name:  user.Name,
		})
	}

	return &dto.FindUsersOutputDTO{
		Paginate: models.Paginate[dto.UserOutputDTO]{
			Page:       page,
			PageSize:   pageSize,
			Total:      int(total),
			TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
			Data:       usersDTO,
		},
	}, nil
}
