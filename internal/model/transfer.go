package model

import (
	"time"

	"github.com/google/uuid"
)

// One row of the transfers table
type Transfer struct {
	TransferId           uuid.UUID `db:"transfer_id" json:"transferId"`
	SenderAccountId      uuid.UUID `db:"sender_account_id" json:"senderAccountId"`
	ReceiverAccountId    uuid.UUID `db:"receiver_account_id" json:"receiverAccountId"`
	TransferAmountInKobo int64     `db:"transfer_amount_in_kobo" json:"transferAmountInKobo"`
	TransferCreatedAt    time.Time `db:"transfer_created_at" json:"transferCreatedAt"`
}