package handler

import (
	"boilerplate-go-architecture-hexagonal/internal/bound"
	"boilerplate-go-architecture-hexagonal/internal/core/model"
	"boilerplate-go-architecture-hexagonal/internal/core/service"
	"encoding/json"

	"net/http"
)

type UserHandler struct {
	userS *service.UserService
}

func NewUserHandler(userS *service.UserService) *UserHandler {
	return &UserHandler{
		userS: userS,
	}
}

func (s *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var userDTO bound.UserDTO
	err := json.NewDecoder(r.Body).Decode(&userDTO)
	if err != nil {
		http.Error(w, "Requisição inválida", http.StatusBadRequest)
		return
	}

	err = s.userS.Create(ctx, model.User(userDTO))
	if err != nil {
		http.Error(w, "Falha ao criar usuário", http.StatusInternalServerError)
		return
	}

	// span.SetStatus(codes.Ok, "Requisição processada com sucesso")
	w.WriteHeader(http.StatusCreated)
}
