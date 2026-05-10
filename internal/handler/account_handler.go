package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/middleware"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type AccountHandler struct {
	accountService *service.AccountService
}

func NewAccountHandler(accountService *service.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

// CreateAccount POST /api/accounts
func (handler *AccountHandler) CreateAccount(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	account, err := handler.accountService.CreateAccount(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusCreated, account)
}

// GetAccounts GET /api/accounts
func (handler *AccountHandler) GetAccounts(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accounts, err := handler.accountService.GetUserAccounts(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, accounts)
}

// GetAccount GET /api/accounts/{id}
func (handler *AccountHandler) GetAccount(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accountID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidAccountID)
		return
	}

	account, err := handler.accountService.GetAccountByID(accountID, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusNotFound, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, account)
}
