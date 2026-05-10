package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type AdminHandler struct {
	userService *service.UserService
	cardService *service.CardService
}

func NewAdminHandler(userService *service.UserService, cardService *service.CardService) *AdminHandler {
	return &AdminHandler{
		userService: userService,
		cardService: cardService,
	}
}

// GetAllUsers GET /admin/users
func (handler *AdminHandler) GetAllUsers(writer http.ResponseWriter, request *http.Request) {
	users, err := handler.userService.GetAllUsers()
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, users)
}

// GetUserById GET /admin/users/{id}
func (handler *AdminHandler) GetUserById(writer http.ResponseWriter, request *http.Request) {
	userID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidUserID)
		return
	}

	user, err := handler.userService.GetUserByID(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, user)
}

// BlockCard PUT /admin/cards/{id}/block
func (handler *AdminHandler) BlockCard(writer http.ResponseWriter, request *http.Request) {
	cardID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidCardID)
		return
	}

	err := handler.cardService.BlockCard(cardID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponseWithMessage(writer, http.StatusOK, "card blocked successfully")
}

// UnblockCard PUT /admin/cards/{id}/unblock
func (handler *AdminHandler) UnblockCard(writer http.ResponseWriter, request *http.Request) {
	cardID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidCardID)
		return
	}

	err := handler.cardService.UnblockCard(cardID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponseWithMessage(writer, http.StatusOK, "card unblocked successfully")
}
