package dto

type LoginInputDTO struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginOutputDTO struct {
	Token string        `json:"token"`
	User  UserOutputDTO `json:"user"`
}
