package bound

import "boilerplate-go-architecture-hexagonal/internal/core/model"

type UserDTO struct {
	Name string `json:"name"`
	Cpf  string `json:"cpf"`
}

func UserDTOtoModel(user UserDTO) model.User {
	return model.User{
		Name: user.Name,
		Cpf:  user.Cpf,
	}
}
