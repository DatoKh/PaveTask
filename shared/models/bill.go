package models

import (
	"time"
)

type Bill struct {
	ID                 int64      `json:"id"`
	CustomerID         string     `json:"customer_id"`
	Currency           Currency   `json:"currency"`
	Status             BillStatus `json:"status"`
	TotalAmount        float64    `json:"total_amount"`
	BillingPeriodStart time.Time  `json:"billing_period_start"`
	BillingPeriodEnd   time.Time  `json:"billing_period_end"`
	ClosedAt           *time.Time `json:"closed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

type LineItem struct {
	ID        int64     `json:"id"`
	BillID    int64     `json:"bill_id"`
	Amount    float64   `json:"amount"`
	Currency  Currency  `json:"currency"`
	Quantity  float64   `json:"quantity"`
	UnitPrice float64   `json:"unit_price"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateBillParams struct {
	CustomerID         string    `json:"customer_id"`
	Currency           Currency  `json:"currency"`
	BillingPeriodStart time.Time `json:"billing_period_start"`
	BillingPeriodEnd   time.Time `json:"billing_period_end"`
}

type CreateLineItemParams struct {
	BillID    int64    `json:"bill_id"`
	Amount    float64  `json:"amount"`
	Currency  Currency `json:"currency"`
	Quantity  float64  `json:"quantity"`
	UnitPrice float64  `json:"unit_price"`
}

type CloseBillRequest struct {
	BillID int64 `json:"bill_id"`
}

type CloseBillResponse struct {
	Success bool `json:"success"`
}

type AddLineItemRequest struct {
	Currency  Currency `json:"currency"`
	Quantity  float64  `json:"quantity"`
	UnitPrice float64  `json:"unit_price"`
}

type AddLineItemResponse struct {
	LineItem *LineItem `json:"line_item"`
}

type GetBillsByStatusResponse struct {
	Bills []*Bill `json:"bills"`
	Count int     `json:"count"`
}

type GetBillsByStatusRequest struct {
	Status string `query:"status"`
}

type GetBillResponse struct {
	Bill      *Bill       `json:"bill"`
	LineItems []*LineItem `json:"line_items"`
}

type CreateBillResponse struct {
	Bill *Bill `json:"bill"`
}

type CreateBillRequest struct {
	CustomerID         string   `json:"customer_id"`
	Currency           Currency `json:"currency"`
	BillingPeriodStart string   `json:"billing_period_start"`
	BillingPeriodEnd   string   `json:"billing_period_end"`
}
