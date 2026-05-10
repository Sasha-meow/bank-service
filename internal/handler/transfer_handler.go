package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/middleware"
	"bank-service/internal/model"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type TransactionHandler struct {
	transactionService *service.TransactionService
}

func NewTransactionHandler(transactionService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

// Transfer POST /api/transfers
func (handler *TransactionHandler) Transfer(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	req, valid := util.DecodeAndValidateJSONRequest[model.TransferRequest](writer, request)
	if !valid {
		return
	}

	if err := handler.transactionService.Transfer(req, userID); err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSONResponseWithMessage(writer, http.StatusOK, "transfer successfully")
}

// Deposit PUT /api/accounts/{id}/deposit
func (handler *TransactionHandler) Deposit(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accountID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidAccountID)
		return
	}

	req, validReq := util.DecodeAndValidateJSONRequest[model.DepositRequest](writer, request)
	if !validReq {
		return
	}

	if err := handler.transactionService.Deposit(accountID, req.Amount, userID); err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSONResponseWithMessage(writer, http.StatusOK, "deposit completed")
}

// Withdraw PUT /api/accounts/{id}/withdraw
func (handler *TransactionHandler) Withdraw(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accountID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidAccountID)
		return
	}

	req, validReq := util.DecodeAndValidateJSONRequest[model.WithdrawRequest](writer, request)
	if !validReq {
		return
	}

	if err := handler.transactionService.Withdraw(accountID, req.Amount, userID); err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSONResponseWithMessage(writer, http.StatusOK, "withdrawal completed")
}

// GetTransactionHistory GET /api/accounts/{id}/transactions
func (handler *TransactionHandler) GetTransactionHistory(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accountID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidAccountID)
		return
	}

	transactions, err := handler.transactionService.GetTransactionHistory(accountID, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusNotFound, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, transactions)
}
