package model

import (
	"time"

	"github.com/google/uuid"
)

// One row of the accounts table
type Account struct {
	AccountId            uuid.UUID `db:"account_id" json:"accountId"`
	AccountHolderName    string    `db:"account_holder_name" json:"accountHolderName"`
	AccountBalanceInKobo int64     `db:"account_balance_in_kobo" json:"accountBalanceInKobo"`
	AccountCreatedAt     time.Time `db:"account_created_at" json:"accountCreatedAt"`
}