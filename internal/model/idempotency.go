package model

import (
	"time"

	"github.com/google/uuid"
)

// One row of the idempotency_keys table
type IdempotencyKey struct {
	IdempotencyKeyValue     string    `db:"idempotency_key_value" json:"idempotencyKeyValue"`
	TransferId              uuid.UUID `db:"transfer_id" json:"transferId"`
	IdempotencyKeyCreatedAt time.Time `db:"idempotency_key_created_at" json:"idempotencyKeyCreatedAt"`
}