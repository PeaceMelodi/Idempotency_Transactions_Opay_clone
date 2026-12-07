package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
	"github.com/PeaceMelodi/opay_clone/internal/repository"
)

var (
	ErrorTransferAmountMustBeAboveZero = errors.New("transfer amount must be above zero")
	ErrorCannotSendMoneyToYourself     = errors.New("sender and receiver must be different accounts")
	ErrorAccountNotFound               = errors.New("account not found")
	ErrorSenderHasNotEnoughMoney       = errors.New("sender does not have enough money")
)

// Plain transfer: no receipt number, so repeating the request moves money again
func TransferMoneyWithoutKeyCheck(requestContext context.Context, databaseConnectionPool *sqlx.DB, senderAccountId uuid.UUID, receiverAccountId uuid.UUID, transferAmountInKobo int64) (model.Transfer, error) {
	transaction, errorStartingTransaction := databaseConnectionPool.BeginTxx(requestContext, nil)
	if errorStartingTransaction != nil {
		return model.Transfer{}, errorStartingTransaction
	}
	// Does nothing after a successful commit, undoes everything if we return early with an error
	defer transaction.Rollback()

	savedTransfer, errorMovingMoney := MoveMoneyInsideTransaction(requestContext, transaction, senderAccountId, receiverAccountId, transferAmountInKobo)
	if errorMovingMoney != nil {
		return model.Transfer{}, errorMovingMoney
	}

	if errorCommitting := transaction.Commit(); errorCommitting != nil {
		return model.Transfer{}, errorCommitting
	}
	return savedTransfer, nil
}

// Shared by plain and safe: moves the money using a transaction that is already open
func MoveMoneyInsideTransaction(requestContext context.Context, transaction *sqlx.Tx, senderAccountId uuid.UUID, receiverAccountId uuid.UUID, transferAmountInKobo int64) (model.Transfer, error) {
	if transferAmountInKobo <= 0 {
		return model.Transfer{}, ErrorTransferAmountMustBeAboveZero
	}
	if senderAccountId == receiverAccountId {
		return model.Transfer{}, ErrorCannotSendMoneyToYourself
	}

	// Always lock the smaller id first, so two opposite transfers can never block each other forever
	firstAccountIdToLock, secondAccountIdToLock := senderAccountId, receiverAccountId
	if receiverAccountId.String() < senderAccountId.String() {
		firstAccountIdToLock, secondAccountIdToLock = receiverAccountId, senderAccountId
	}
	lockedFirstAccount, errorLockingFirstAccount := repository.GetAccountAndLockRow(requestContext, transaction, firstAccountIdToLock)
	if errorLockingFirstAccount != nil {
		return model.Transfer{}, translateMissingAccountError(errorLockingFirstAccount)
	}
	lockedSecondAccount, errorLockingSecondAccount := repository.GetAccountAndLockRow(requestContext, transaction, secondAccountIdToLock)
	if errorLockingSecondAccount != nil {
		return model.Transfer{}, translateMissingAccountError(errorLockingSecondAccount)
	}

	lockedSenderAccount := lockedFirstAccount
	if lockedSecondAccount.AccountId == senderAccountId {
		lockedSenderAccount = lockedSecondAccount
	}
	if lockedSenderAccount.AccountBalanceInKobo < transferAmountInKobo {
		return model.Transfer{}, ErrorSenderHasNotEnoughMoney
	}

	if errorSubtracting := repository.SubtractFromAccountBalance(requestContext, transaction, senderAccountId, transferAmountInKobo); errorSubtracting != nil {
		return model.Transfer{}, errorSubtracting
	}
	if errorAdding := repository.AddToAccountBalance(requestContext, transaction, receiverAccountId, transferAmountInKobo); errorAdding != nil {
		return model.Transfer{}, errorAdding
	}

	return repository.InsertTransfer(requestContext, transaction, senderAccountId, receiverAccountId, transferAmountInKobo)
}

func translateMissingAccountError(errorFromDatabase error) error {
	if errors.Is(errorFromDatabase, sql.ErrNoRows) {
		return ErrorAccountNotFound
	}
	return errorFromDatabase
}