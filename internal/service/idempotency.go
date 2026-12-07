package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
	"github.com/PeaceMelodi/opay_clone/internal/repository"
)

var ErrorIdempotencyKeyIsMissing = errors.New("idempotency key is required for a safe transfer")

// Safe transfer. The bool is true when this key was already used, so no new money moved
func TransferMoneyWithKeyCheck(requestContext context.Context, databaseConnectionPool *sqlx.DB, idempotencyKeyValue string, senderAccountId uuid.UUID, receiverAccountId uuid.UUID, transferAmountInKobo int64) (model.Transfer, bool, error) {
	if strings.TrimSpace(idempotencyKeyValue) == "" {
		return model.Transfer{}, false, ErrorIdempotencyKeyIsMissing
	}

	transaction, errorStartingTransaction := databaseConnectionPool.BeginTxx(requestContext, nil)
	if errorStartingTransaction != nil {
		return model.Transfer{}, false, errorStartingTransaction
	}
	defer transaction.Rollback()

	// Key check: was this receipt number used before?
	foundIdempotencyKey, keyWasFound, errorFindingKey := repository.FindIdempotencyKey(requestContext, transaction, idempotencyKeyValue)
	if errorFindingKey != nil {
		return model.Transfer{}, false, errorFindingKey
	}
	if keyWasFound {
		originalTransfer, errorReadingOriginalTransfer := repository.GetTransferById(requestContext, transaction, foundIdempotencyKey.TransferId)
		return originalTransfer, true, errorReadingOriginalTransfer
	}

	savedTransfer, errorMovingMoney := MoveMoneyInsideTransaction(requestContext, transaction, senderAccountId, receiverAccountId, transferAmountInKobo)
	if errorMovingMoney != nil {
		return model.Transfer{}, false, errorMovingMoney
	}

	errorSavingKey := repository.InsertIdempotencyKey(requestContext, transaction, idempotencyKeyValue, savedTransfer.TransferId)
	if errorSavingKey != nil {
		if keyAlreadySavedByAnotherRequest(errorSavingKey) {
			// A twin request won the race: undo our work and return its transfer
			transaction.Rollback()
			return readTransferOfExistingKey(requestContext, databaseConnectionPool, idempotencyKeyValue)
		}
		return model.Transfer{}, false, errorSavingKey
	}

	if errorCommitting := transaction.Commit(); errorCommitting != nil {
		return model.Transfer{}, false, errorCommitting
	}
	return savedTransfer, false, nil
}

// Postgres error code 23505 means "this unique value already exists"
func keyAlreadySavedByAnotherRequest(errorFromDatabase error) bool {
	var postgresError *pgconn.PgError
	return errors.As(errorFromDatabase, &postgresError) && postgresError.Code == "23505"
}

func readTransferOfExistingKey(requestContext context.Context, databaseConnectionPool *sqlx.DB, idempotencyKeyValue string) (model.Transfer, bool, error) {
	foundIdempotencyKey, _, errorFindingKey := repository.FindIdempotencyKey(requestContext, databaseConnectionPool, idempotencyKeyValue)
	if errorFindingKey != nil {
		return model.Transfer{}, false, errorFindingKey
	}
	originalTransfer, errorReadingOriginalTransfer := repository.GetTransferById(requestContext, databaseConnectionPool, foundIdempotencyKey.TransferId)
	return originalTransfer, true, errorReadingOriginalTransfer
}