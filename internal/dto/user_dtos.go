package dto

import "template/pkg/models"

type CreateUserInputDTO struct {
	CPF      string `json:"cpf" validate:"required"`
	Email    string `json:"email" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type GenerateResetTokenInputDTO struct {
	Email string `json:"email"`
}

type ResetPasswordInputDTO struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type UserOutputDTO struct {
	ID    string `json:"id"`
	CPF   string `json:"cpf"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type UpdateUserInputDTO struct {
	CPF      *string `json:"cpf"`
	Email    *string `json:"email"`
	Name     *string `json:"name"`
	Password *string `json:"password"`
}

type FindUsersInputDTO struct {
	Email *string `json:"email"`
	CPF   *string `json:"cpf"`
	Name  *string `json:"name"`
}

type FindUsersOutputDTO struct {
	models.Paginate[UserOutputDTO]
}
