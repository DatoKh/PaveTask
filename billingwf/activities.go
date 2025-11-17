package billingwf

import (
	"context"

	"encore.app/fees/repository"
	"encore.app/shared/models"
)

var BillRepo *repository.BillRepository

func CloseBillActivity(ctx context.Context, billID int64) error {
	bill, err := BillRepo.GetBillByID(ctx, billID)
	if err != nil {
		return err
	}

	if bill.Status == models.BillStatusClosed {
		return nil
	}

	return BillRepo.UpdateBillStatus(ctx, billID, models.BillStatusClosed)
}
