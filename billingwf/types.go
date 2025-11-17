package billingwf

import "time"

type AutoCloseBillInput struct {
	BillID int64     `json:"bill_id"`
	EndsAt time.Time `json:"ends_at"`
}
