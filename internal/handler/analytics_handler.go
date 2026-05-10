package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/middleware"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
	"time"
)

type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
}

func NewAnalyticsHandler(analyticsService *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

// getAnalyticsParams считывает параметры year и month из запроса
func getAnalyticsParams(request *http.Request) (int, int) {
	year := util.GetQueryParamInt(request, constant.Year, time.Now().Year())
	month := util.GetQueryParamInt(request, constant.Month, int(time.Now().Month()))

	return year, month
}

// getDaysParam считывает параметр days
func getDaysParam(request *http.Request) int {
	days := util.GetQueryParamInt(request, constant.Days, 30)
	if days < 1 {
		days = constant.MinDays
	}
	if days > constant.MaxDays {
		days = constant.MaxDays
	}

	return days
}

// GetExpenses GET /api/analytics/expenses?year=2025&month=1
func (handler *AnalyticsHandler) GetExpenses(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	year, month := getAnalyticsParams(request)

	expenses, err := handler.analyticsService.GetExpenses(userID, year, month)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, expenses)
}

// GetIncome GET /api/analytics/income?year=2025&month=1
func (handler *AnalyticsHandler) GetIncome(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	year, month := getAnalyticsParams(request)

	income, err := handler.analyticsService.GetIncome(userID, year, month)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, income)
}

// GetCreditLoad GET /api/analytics/credit-load
func (handler *AnalyticsHandler) GetCreditLoad(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	load, err := handler.analyticsService.GetCreditLoad(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, load)
}

// GetForecast GET /api/accounts/{id}/forecast?days=30
func (handler *AnalyticsHandler) GetForecast(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	accountID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidAccountID)
		return
	}

	days := getDaysParam(request)

	forecast, err := handler.analyticsService.GetBalanceForecast(accountID, userID, days)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusNotFound, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, forecast)
}
