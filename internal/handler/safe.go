package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
	"github.com/PeaceMelodi/opay_clone/internal/service"
)

// What the safe endpoint sends back: the transfer, plus whether the key was already used
type SafeTransferResponseBody struct {
	Transfer          model.Transfer `json:"transfer"`
	KeyWasAlreadyUsed bool           `json:"keyWasAlreadyUsed"`
}

// Builds the safe endpoint: the receipt number comes from the Idempotency-Key header
func MakeSafeTransferHandler(databaseConnectionPool *sqlx.DB) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, incomingRequest *http.Request) {
		idempotencyKeyValue := incomingRequest.Header.Get("Idempotency-Key")

		transferRequestBody := TransferRequestBody{}
		if errorReadingBody := json.NewDecoder(incomingRequest.Body).Decode(&transferRequestBody); errorReadingBody != nil {
			writeErrorResponse(responseWriter, http.StatusBadRequest, "request body is not valid")
			return
		}

		savedTransfer, keyWasAlreadyUsed, errorTransferring := service.TransferMoneyWithKeyCheck(
			incomingRequest.Context(),
			databaseConnectionPool,
			idempotencyKeyValue,
			transferRequestBody.SenderAccountId,
			transferRequestBody.ReceiverAccountId,
			transferRequestBody.TransferAmountInKobo,
		)
		if errorTransferring != nil {
			writeTransferErrorResponse(responseWriter, errorTransferring)
			return
		}

		statusCode := http.StatusCreated
		if keyWasAlreadyUsed {
			statusCode = http.StatusOK
		}
		writeJsonResponse(responseWriter, statusCode, SafeTransferResponseBody{
			Transfer:          savedTransfer,
			KeyWasAlreadyUsed: keyWasAlreadyUsed,
		})
	}
}