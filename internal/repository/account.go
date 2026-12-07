package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/PeaceMelodi/opay_clone/internal/model"
)

func GetAllAccounts(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) ([]model.Account, error) {
	allAccounts := []model.Account{}
	errorReadingAccounts := sqlx.SelectContext(
		requestContext,
		databaseOrTransaction,
		&allAccounts,
		`SELECT account_id, account_holder_name, account_balance_in_kobo, account_created_at
		 FROM accounts
		 ORDER BY account_created_at, account_holder_name`,
	)
	return allAccounts, errorReadingAccounts
}

func GetAccountAndLockRow(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, accountId uuid.UUID) (model.Account, error) {
	lockedAccount := model.Account{}
	errorLockingAccount := sqlx.GetContext(
		requestContext,
		databaseOrTransaction,
		&lockedAccount,
		`SELECT account_id, account_holder_name, account_balance_in_kobo, account_created_at
		 FROM accounts
		 WHERE account_id = $1
		 FOR UPDATE`,
		accountId,
	)
	return lockedAccount, errorLockingAccount
}

func SubtractFromAccountBalance(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, accountId uuid.UUID, amountToSubtractInKobo int64) error {
	_, errorSubtracting := databaseOrTransaction.ExecContext(
		requestContext,
		`UPDATE accounts
		 SET account_balance_in_kobo = account_balance_in_kobo - $1
		 WHERE account_id = $2`,
		amountToSubtractInKobo,
		accountId,
	)
	return errorSubtracting
}

func AddToAccountBalance(requestContext context.Context, databaseOrTransaction sqlx.ExtContext, accountId uuid.UUID, amountToAddInKobo int64) error {
	_, errorAdding := databaseOrTransaction.ExecContext(
		requestContext,
		`UPDATE accounts
		 SET account_balance_in_kobo = account_balance_in_kobo + $1
		 WHERE account_id = $2`,
		amountToAddInKobo,
		accountId,
	)
	return errorAdding
}

func DeleteAllAccounts(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) error {
	_, errorDeleting := databaseOrTransaction.ExecContext(requestContext, `DELETE FROM accounts`)
	return errorDeleting
}

func InsertStartingAccounts(requestContext context.Context, databaseOrTransaction sqlx.ExtContext) error {
	_, errorInserting := databaseOrTransaction.ExecContext(
		requestContext,
		// Each starting account now gets 10,000 naira (1,000,000 kobo)
		`INSERT INTO accounts (account_holder_name, account_balance_in_kobo)
		 VALUES ('Ada', 1000000), ('Tunde', 1000000), ('Chioma', 1000000)`,
	)
	return errorInserting
}