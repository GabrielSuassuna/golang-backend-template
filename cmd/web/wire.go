//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
	"github.com/wneessen/go-mail"
	"template/internal/infra/database"
	"template/internal/infra/web"
	"template/internal/interfaces"
	"template/internal/usecase"
)

var setUserRepositoryDependency = wire.NewSet(
	database.NewUserRepository,
	wire.Bind(new(interfaces.UserRepositoryInterface), new(*database.UserRepository)),
)

func NewMailUseCase(client *mail.Client) *usecase.MailUseCase {
	wire.Build(usecase.NewMailUseCase)
	return &usecase.MailUseCase{}
}

func NewAuthUseCase(userRepository interfaces.UserRepositoryInterface) *usecase.AuthUseCase {
	wire.Build(usecase.NewAuthUseCase)
	return &usecase.AuthUseCase{}
}

func NewUserUseCase(userRepository interfaces.UserRepositoryInterface, validate *validator.Validate, mailUseCase *usecase.MailUseCase) *usecase.UserUseCase {
	wire.Build(usecase.NewUserUseCase)
	return &usecase.UserUseCase{}
}

func NewAuthHandler(router chi.Router) *web.AuthHandler {
	wire.Build(
		setUserRepositoryDependency,
		NewAuthUseCase,
		web.NewAuthHandler,
	)
	return &web.AuthHandler{}
}

func NewUserHandler(router chi.Router, validate *validator.Validate, client *mail.Client) *web.UserHandler {
	wire.Build(
		setUserRepositoryDependency,
		NewMailUseCase,
		NewUserUseCase,
		web.NewUserHandler,
	)
	return &web.UserHandler{}
}
