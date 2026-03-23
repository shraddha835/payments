package main

import "time"

type CardStatus string

const (
	ACTIVE  CardStatus = "ACTIVE"
	BLOCKED CardStatus = "BLOCKED"
)

type Card struct {
	CardNumber string
	CardHolder string
	PinHash    string
	Balance    float64
	Status     CardStatus
}

type TransactionStatus string

const (
	SUCCESS TransactionStatus = "SUCCESS"
	FAILED  TransactionStatus = "FAILED"
)

type TransactionType string

const (
	Withdraw TransactionType = "withdraw"
	Topup    TransactionType = "topup"
)

type Transaction struct {
	TransactionID string
	CardNumber    string
	Type          TransactionType
	Amount        float64
	Status        TransactionStatus
	Timestamp     time.Time
}
