package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
)

// Saves a transfer and returns the saved row
func InsertTransfer(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, senderAccountId uuid.UUID, receiverAccountId uuid.UUID, transferAmountInKobo int64) (model.Transfer, error) {
	savedTransfer := model.Transfer{}
	errorInserting := sqlx.GetContext(
		requestContext,
		databaseOrTransaction,
		&savedTransfer,
		`INSERT INTO transfers (sender_account_id, receiver_account_id, transfer_amount_in_kobo)
		 VALUES ($1, $2, $3)
		 RETURNING transfer_id, sender_account_id, receiver_account_id, transfer_amount_in_kobo, transfer_created_at`,
		senderAccountId,
		receiverAccountId,
		transferAmountInKobo,
	)
	return savedTransfer, errorInserting
}

// Reads one transfer by its id
func GetTransferById(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, transferId uuid.UUID) (model.Transfer, error) {
	foundTransfer := model.Transfer{}
	errorReading := sqlx.GetContext(
		requestContext,
		databaseOrTransaction,
		&foundTransfer,
		`SELECT transfer_id, sender_account_id, receiver_account_id, transfer_amount_in_kobo, transfer_created_at
		 FROM transfers
		 WHERE transfer_id = $1`,
		transferId,
	)
	return foundTransfer, errorReading
}

// Reads every transfer, newest first
func GetAllTransfers(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) ([]model.Transfer, error) {
	allTransfers := []model.Transfer{}
	errorReading := sqlx.SelectContext(
		requestContext,
		databaseOrTransaction,
		&allTransfers,
		`SELECT transfer_id, sender_account_id, receiver_account_id, transfer_amount_in_kobo, transfer_created_at
		 FROM transfers
		 ORDER BY transfer_created_at DESC`,
	)
	return allTransfers, errorReading
}

// Removes every transfer (used by reset)
func DeleteAllTransfers(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) error {
	_, errorDeleting := databaseOrTransaction.ExecContext(requestContext, `DELETE FROM transfers`)
	return errorDeleting
}