package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/service"
)

// What the browser sends when asking for a transfer
type TransferRequestBody struct {
	SenderAccountId      uuid.UUID `json:"senderAccountId"`
	ReceiverAccountId    uuid.UUID `json:"receiverAccountId"`
	TransferAmountInKobo int64     `json:"transferAmountInKobo"`
}

// Builds the plain endpoint: any key sent by the browser is ignored
func MakePlainTransferHandler(databaseConnectionPool *sqlx.DB) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, incomingRequest *http.Request) {
		transferRequestBody := TransferRequestBody{}
		if errorReadingBody := json.NewDecoder(incomingRequest.Body).Decode(&transferRequestBody); errorReadingBody != nil {
			writeErrorResponse(responseWriter, http.StatusBadRequest, "request body is not valid")
			return
		}

		savedTransfer, errorTransferring := service.TransferMoneyWithoutKeyCheck(
			incomingRequest.Context(),
			databaseConnectionPool,
			transferRequestBody.SenderAccountId,
			transferRequestBody.ReceiverAccountId,
			transferRequestBody.TransferAmountInKobo,
		)
		if errorTransferring != nil {
			writeTransferErrorResponse(responseWriter, errorTransferring)
			return
		}

		writeJsonResponse(responseWriter, http.StatusCreated, savedTransfer)
	}
}

func writeJsonResponse(responseWriter http.ResponseWriter, statusCode int, responseData any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)
	json.NewEncoder(responseWriter).Encode(responseData)
}

func writeErrorResponse(responseWriter http.ResponseWriter, statusCode int, errorMessage string) {
	writeJsonResponse(responseWriter, statusCode, map[string]string{"error": errorMessage})
}

// Turns a service error into the right status code for the browser
func writeTransferErrorResponse(responseWriter http.ResponseWriter, errorFromService error) {
	switch {
	case errors.Is(errorFromService, service.ErrorTransferAmountMustBeAboveZero),
		errors.Is(errorFromService, service.ErrorCannotSendMoneyToYourself),
		errors.Is(errorFromService, service.ErrorIdempotencyKeyIsMissing):
		writeErrorResponse(responseWriter, http.StatusBadRequest, errorFromService.Error())
	case errors.Is(errorFromService, service.ErrorAccountNotFound):
		writeErrorResponse(responseWriter, http.StatusNotFound, errorFromService.Error())
	case errors.Is(errorFromService, service.ErrorSenderHasNotEnoughMoney):
		writeErrorResponse(responseWriter, http.StatusUnprocessableEntity, errorFromService.Error())
	default:
		writeErrorResponse(responseWriter, http.StatusInternalServerError, "something went wrong on the server")
	}
}