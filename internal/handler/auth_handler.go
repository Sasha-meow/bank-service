package handler

import (
	"bank-service/internal/model"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register обрабатывает POST /register
func (authHandler *AuthHandler) Register(writer http.ResponseWriter, request *http.Request) {
	req, valid := util.DecodeAndValidateJSONRequest[model.RegisterRequest](writer, request)
	if !valid {
		return
	}

	user, err := authHandler.authService.Register(req)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusCreated, user)
}

// Login обрабатывает POST /login
func (authHandler *AuthHandler) Login(writer http.ResponseWriter, request *http.Request) {
	req, valid := util.DecodeAndValidateJSONRequest[model.LoginRequest](writer, request)
	if !valid {
		return
	}

	token, user, err := authHandler.authService.Login(req)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusUnauthorized, err.Error())
		return
	}

	response := model.LoginResponse{
		Token: token,
		User:  user,
	}

	util.WriteJSONResponse(writer, http.StatusOK, response)
}
