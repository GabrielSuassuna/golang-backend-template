package entity

import (
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"strings"
)

type User struct {
	gorm.Model
	ID                uuid.UUID `gorm:"type:uuid;default:gen_random_uuid()"`
	Email             string    `gorm:"unique"`
	Name              string
	Password          string
	CPF               string `gorm:"unique"`
	Active            bool
	VerificationToken string
	ResetToken        string
}

func NewUser(cpf, email, password, name string) (*User, error) {
	user := &User{
		CPF:               cpf,
		Email:             email,
		Password:          password,
		Name:              name,
		Active:            false,
		VerificationToken: "",
	}

	user.RemoveSpecialCharactersFromCPF()
	err := user.GenerateVerificationToken()

	if err != nil {
		return nil, err
	}

	err = user.HashPassword()

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *User) ComparePassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))

	if err != nil {
		return err
	}

	return nil
}

func (u *User) HashPassword() error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	u.Password = string(passwordHash)

	return nil
}

func (u *User) RemoveSpecialCharactersFromCPF() {
	u.CPF = strings.ReplaceAll(u.CPF, ".", "")
	u.CPF = strings.ReplaceAll(u.CPF, "-", "")
}

func (u *User) GenerateVerificationToken() error {
	token, err := bcrypt.GenerateFromPassword([]byte(u.Email), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	u.VerificationToken = string(token)

	return nil
}

func (u *User) GenerateResetToken() error {
	token, err := bcrypt.GenerateFromPassword([]byte(u.Email), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	u.ResetToken = string(token)

	return nil
}
