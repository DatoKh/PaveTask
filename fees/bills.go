package fees

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"encore.app/billingwf"
	"encore.app/fees/repository"
	"encore.app/shared/models"
	"encore.app/temporalclient"
	"encore.dev/storage/sqldb"
	"go.temporal.io/sdk/client"
)

var db = sqldb.Named("fees")

var billRepo *repository.BillRepository

func init() {
	billRepo = repository.NewBillRepository(db.Stdlib())
	temporalclient.Init()
}

// CreateBill creates a new bill for a customer
//
//encore:api public method=POST path=/bills
func CreateBill(ctx context.Context, req *models.CreateBillRequest) (*models.CreateBillResponse, error) {
	start, err := parseTime(req.BillingPeriodStart)
	if err != nil {
		return nil, err
	}

	end, err := parseTime(req.BillingPeriodEnd)
	if err != nil {
		return nil, err
	}

	bill, err := billRepo.CreateBill(ctx, models.CreateBillParams{
		CustomerID:         req.CustomerID,
		Currency:           req.Currency,
		BillingPeriodStart: start,
		BillingPeriodEnd:   end,
	})

	if err != nil {
		return nil, err
	}

	go func(billID int64, endsAt time.Time) {
		wfID := fmt.Sprintf("auto-close-bill-%d", billID)
		_, err := temporalclient.Client.ExecuteWorkflow(
			context.Background(),
			client.StartWorkflowOptions{
				ID:        wfID,
				TaskQueue: "billing-task-queue",
			},
			billingwf.AutoCloseBillWorkflow,
			billingwf.AutoCloseBillInput{
				BillID: billID,
				EndsAt: endsAt,
			},
		)
		if err != nil {
			log.Printf("failed to start Temporal workflow for bill %d: %v", billID, err)
		}
	}(bill.ID, bill.BillingPeriodEnd)

	return &models.CreateBillResponse{Bill: bill}, nil
}

// GetBill retrieves a bill by ID with its line items
//
//encore:api public method=GET path=/bills/:id
func GetBill(ctx context.Context, id int64) (*models.GetBillResponse, error) {
	bill, err := billRepo.GetBillByID(ctx, id)
	if err != nil {
		return nil, err
	}

	lineItems, err := billRepo.GetLineItemsByBillID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &models.GetBillResponse{
		Bill:      bill,
		LineItems: lineItems,
	}, nil
}

// GetBillsByStatus retrieves all bills with a specific status (OPEN or CLOSED)
//
//encore:api public method=GET path=/bills
func GetBillsByStatus(ctx context.Context, req *models.GetBillsByStatusRequest) (*models.GetBillsByStatusResponse, error) {
	status := models.BillStatus(req.Status)

	bills, err := billRepo.GetBillsByStatus(ctx, status)
	if err != nil {
		return nil, err
	}

	return &models.GetBillsByStatusResponse{
		Bills: bills,
		Count: len(bills),
	}, nil
}

// AddLineItem adds a line item to a bill
//
//encore:api public method=POST path=/bills/:billID/line-items
func AddLineItem(ctx context.Context, billID int64, req *models.AddLineItemRequest) (*models.AddLineItemResponse, error) {
	existingBill, err := billRepo.GetBillByID(ctx, billID)
	if err != nil {
		return nil, err
	}

	if existingBill.Status == models.BillStatusClosed {
		return nil, errors.New("bill is closed, you can not add a new line item")
	}

	// Create line item using repository
	lineItem, err := billRepo.CreateLineItem(ctx, models.CreateLineItemParams{
		BillID:    billID,
		Amount:    req.Quantity * req.UnitPrice,
		Currency:  req.Currency,
		Quantity:  req.Quantity,
		UnitPrice: req.UnitPrice,
	})

	if err != nil {
		return nil, err
	}

	lineItems, err := billRepo.GetLineItemsByBillID(ctx, billID)
	if err != nil {
		return nil, err
	}

	totalAmount := 0.0
	for _, item := range lineItems {
		totalAmount += item.Amount
	}

	err = billRepo.UpdateBillTotalAmount(ctx, billID, totalAmount)
	if err != nil {
		return nil, err
	}

	return &models.AddLineItemResponse{LineItem: lineItem}, nil
}

// CloseBill closes an open bill
//
//encore:api public method=POST path=/bills/:id/close
func CloseBill(ctx context.Context, id int64) (*models.CloseBillResponse, error) {
	existingBill, err := billRepo.GetBillByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if existingBill.Status == models.BillStatusClosed {
		return &models.CloseBillResponse{Success: true}, nil
	}

	updateErr := billRepo.UpdateBillStatus(ctx, id, models.BillStatusClosed)
	if updateErr != nil {
		return nil, updateErr
	}

	return &models.CloseBillResponse{Success: true}, nil
}

func parseTime(dateStr string) (time.Time, error) {
	return time.Parse(time.DateOnly, dateStr)
}
