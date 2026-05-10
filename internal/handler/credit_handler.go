package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/middleware"
	"bank-service/internal/model"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type CreditHandler struct {
	creditService *service.CreditService
}

func NewCreditHandler(creditService *service.CreditService) *CreditHandler {
	return &CreditHandler{
		creditService: creditService,
	}
}

// CreateCredit POST /api/credits
func (handler *CreditHandler) CreateCredit(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	req, valid := util.DecodeAndValidateJSONRequest[model.CreateCreditRequest](writer, request)
	if !valid {
		return
	}

	credit, schedules, err := handler.creditService.CreateCredit(req, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	response := model.CreditWithScheduleResponse{
		Credit:   credit,
		Schedule: schedules,
	}

	util.WriteJSONResponse(writer, http.StatusCreated, response)
}

// GetCredits GET /api/credits
func (handler *CreditHandler) GetCredits(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	credits, err := handler.creditService.GetUserCredits(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, credits)
}

// GetCreditSchedule GET /api/credits/{id}/schedule
func (handler *CreditHandler) GetCreditSchedule(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	creditID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidCreditID)
		return
	}

	credit, schedules, err := handler.creditService.GetCreditWithSchedule(creditID, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusNotFound, err.Error())
		return
	}

	response := model.CreditWithScheduleResponse{
		Credit:   credit,
		Schedule: schedules,
	}

	util.WriteJSONResponse(writer, http.StatusOK, response)
}
