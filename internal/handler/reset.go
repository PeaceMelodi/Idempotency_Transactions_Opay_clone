package handler

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/repository"
)

func MakeResetHandler(databaseConnectionPool *sqlx.DB) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, incomingRequest *http.Request) {
		requestContext := incomingRequest.Context()

		transaction, errorStartingTransaction := databaseConnectionPool.BeginTxx(requestContext, nil)
		if errorStartingTransaction != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not start reset")
			return
		}
		defer transaction.Rollback()

		if errorDeletingKeys := repository.DeleteAllIdempotencyKeys(requestContext, transaction); errorDeletingKeys != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not wipe idempotency keys")
			return
		}
		if errorDeletingTransfers := repository.DeleteAllTransfers(requestContext, transaction); errorDeletingTransfers != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not wipe transfers")
			return
		}
		if errorDeletingAccounts := repository.DeleteAllAccounts(requestContext, transaction); errorDeletingAccounts != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not wipe accounts")
			return
		}
		if errorInsertingAccounts := repository.InsertStartingAccounts(requestContext, transaction); errorInsertingAccounts != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not create starting accounts")
			return
		}

		if errorCommitting := transaction.Commit(); errorCommitting != nil {
			writeErrorResponse(responseWriter, http.StatusInternalServerError, "could not finish reset")
			return
		}

		writeJsonResponse(responseWriter, http.StatusOK, map[string]string{"message": "everything was reset"})
	}
}