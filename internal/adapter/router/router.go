package router

import (
	"boilerplate-go-architecture-hexagonal/internal/adapter/handler"
	"net/http"
)

func NewRouter(
	userHandler *handler.UserHandler,
) http.Handler {
	router := http.NewServeMux()

	router.HandleFunc("POST /user", userHandler.CreateUser)

	return router
}
