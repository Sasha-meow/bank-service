package handler

import (
	"bank-service/internal/constant"
	"bank-service/internal/middleware"
	"bank-service/internal/model"
	"bank-service/internal/service"
	"bank-service/internal/util"
	"net/http"
)

type CardHandler struct {
	cardService *service.CardService
}

func NewCardHandler(cardService *service.CardService) *CardHandler {
	return &CardHandler{
		cardService: cardService,
	}
}

// CreateCard POST /api/cards
func (handler *CardHandler) CreateCard(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	req, valid := util.DecodeAndValidateJSONRequest[model.CreateCardRequest](writer, request)
	if !valid {
		return
	}

	card, err := handler.cardService.CreateCard(req.AccountID, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusCreated, card)
}

// GetCards GET /api/cards
func (handler *CardHandler) GetCards(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	cards, err := handler.cardService.GetUserCards(userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusInternalServerError, err.Error())
		return
	}

	util.WriteJSONResponse(writer, http.StatusOK, cards)
}

// GetCard GET /api/cards/{id}
func (handler *CardHandler) GetCard(writer http.ResponseWriter, request *http.Request) {
	userID, ok := middleware.GetUserIDFromRequest(writer, request)
	if !ok {
		return
	}

	cardID, valid := util.GetPathParamInt64(request, constant.ID)
	if !valid {
		util.WriteJSONResponseWithMessage(writer, http.StatusBadRequest, constant.ErrorInvalidCardID)
		return
	}

	card, cardNumber, expiry, err := handler.cardService.GetCard(cardID, userID)
	if err != nil {
		util.WriteJSONResponseWithMessage(writer, http.StatusNotFound, err.Error())
		return
	}

	response := model.CardDetailsResponse{
		ID:         card.ID,
		CardLast4:  card.CardLast4,
		CardNumber: cardNumber,
		Expiry:     expiry,
		IsActive:   card.IsActive,
	}

	util.WriteJSONResponse(writer, http.StatusOK, response)
}
