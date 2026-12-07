package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
)

// Looks for a receipt number. The second value says whether it was found
func FindIdempotencyKey(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, idempotencyKeyValue string) (model.IdempotencyKey, bool, error) {
	foundIdempotencyKey := model.IdempotencyKey{}
	errorReading := sqlx.GetContext(
		requestContext,
		databaseOrTransaction,
		&foundIdempotencyKey,
		`SELECT idempotency_key_value, transfer_id, idempotency_key_created_at
		 FROM idempotency_keys
		 WHERE idempotency_key_value = $1`,
		idempotencyKeyValue,
	)
	if errors.Is(errorReading, sql.ErrNoRows) {
		return model.IdempotencyKey{}, false, nil
	}
	if errorReading != nil {
		return model.IdempotencyKey{}, false, errorReading
	}
	return foundIdempotencyKey, true, nil
}

// Saves a receipt number and links it to the transfer it created
func InsertIdempotencyKey(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, idempotencyKeyValue string, transferId uuid.UUID) error {
	_, errorInserting := databaseOrTransaction.ExecContext(
		requestContext,
		`INSERT INTO idempotency_keys (idempotency_key_value, transfer_id)
		 VALUES ($1, $2)`,
		idempotencyKeyValue,
		transferId,
	)
	return errorInserting
}

// Removes every receipt number (used by reset)
func DeleteAllIdempotencyKeys(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) error {
	_, errorDeleting := databaseOrTransaction.ExecContext(requestContext, `DELETE FROM idempotency_keys`)
	return errorDeleting
}