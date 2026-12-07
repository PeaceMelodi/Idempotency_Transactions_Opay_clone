package handler

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
	"github.com/PeaceMelodi/opay_clone/internal/repository"
)

// Everything the demo page needs to draw itself
type StateResponseBody struct {
	AllAccounts  []model.Account  `json:"allAccounts"`
	AllTransfers []model.Transfer `json:"allTransfers"`
}

func MakeStateHandler(databaseConnectionPool *sqlx.DB) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, incomingRequest *http.Request) {
		allAccounts, errorReadingAccounts := repository.GetAllAccounts(incomingRequest.Context(), databaseConnectionPool)
		if errorReadingAccounts != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not read accounts")
			return
		}

		allTransfers, errorReadingTransfers := repository.GetAllTransfers(incomingRequest.Context(), databaseConnectionPool)
		if errorReadingTransfers != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not read transfers")
			return
		}

		writeJsonResponse(responseWriter, http.StatusOK, StateResponseBody{
			AllAccounts:  allAccounts,
			AllTransfers: allTransfers,
		})
	}
}