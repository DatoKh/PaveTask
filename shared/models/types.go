package models

type Money struct {
	Currency Currency `json:"currency"`
	Amount   float64  `json:"amount"`
}

type Currency string

const (
	CurrencyGEL Currency = "GEL"
	CurrencyUSD Currency = "USD"
)

type BillStatus string

const (
	BillStatusOpen   BillStatus = "OPEN"
	BillStatusClosed BillStatus = "CLOSED"
)
