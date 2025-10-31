package main

import "time"

type OperationType int

const (
	Purchase OperationType = 1

	InstallmentPurchase OperationType = 2

	Withdrawal OperationType = 3

	Payment OperationType = 4
)

type Account struct {
	ID             int64  `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type Transaction struct {
	ID              int64         `json:"transaction_id"`
	AccountID       int64         `json:"account_id"`
	OperationTypeID OperationType `json:"operation_type_id"`
	Amount          float64       `json:"amount"`
	EventDate       time.Time     `json:"-"` // Stored internally but not returned in API response
}

func (o OperationType) IsValid() bool {
	return o >= Purchase && o <= Payment
}
