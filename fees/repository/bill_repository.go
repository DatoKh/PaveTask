package repository

import (
	"context"
	"database/sql"
	"time"

	"encore.app/shared/models"
)

type BillRepository struct {
	db *sql.DB
}

func NewBillRepository(db *sql.DB) *BillRepository {
	return &BillRepository{db: db}
}

func (r *BillRepository) CreateBill(ctx context.Context, params models.CreateBillParams) (*models.Bill, error) {
	query := `
		INSERT INTO bills (customer_id, currency, billing_period_start, billing_period_end)
		VALUES ($1, $2, $3, $4)
		RETURNING id, customer_id, currency, status, total_amount, billing_period_start, 
		          billing_period_end, closed_at, created_at
	`

	var bill models.Bill
	err := r.db.QueryRowContext(
		ctx,
		query,
		params.CustomerID,
		params.Currency,
		params.BillingPeriodStart,
		params.BillingPeriodEnd,
	).Scan(
		&bill.ID,
		&bill.CustomerID,
		&bill.Currency,
		&bill.Status,
		&bill.TotalAmount,
		&bill.BillingPeriodStart,
		&bill.BillingPeriodEnd,
		&bill.ClosedAt,
		&bill.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &bill, nil
}

func (r *BillRepository) GetBillByID(ctx context.Context, billID int64) (*models.Bill, error) {
	query := `
		SELECT id, customer_id, currency, status, total_amount, billing_period_start,
		       billing_period_end, closed_at, created_at
		FROM bills
		WHERE id = $1
	`

	var bill models.Bill
	err := r.db.QueryRowContext(ctx, query, billID).Scan(
		&bill.ID,
		&bill.CustomerID,
		&bill.Currency,
		&bill.Status,
		&bill.TotalAmount,
		&bill.BillingPeriodStart,
		&bill.BillingPeriodEnd,
		&bill.ClosedAt,
		&bill.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &bill, nil
}

func (r *BillRepository) GetBillsByCustomerID(ctx context.Context, customerID string) ([]*models.Bill, error) {
	query := `
		SELECT id, customer_id, currency, status, total_amount, billing_period_start,
		       billing_period_end, closed_at, created_at
		FROM bills
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bills []*models.Bill
	for rows.Next() {
		var bill models.Bill
		err := rows.Scan(
			&bill.ID,
			&bill.CustomerID,
			&bill.Currency,
			&bill.Status,
			&bill.TotalAmount,
			&bill.BillingPeriodStart,
			&bill.BillingPeriodEnd,
			&bill.ClosedAt,
			&bill.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		bills = append(bills, &bill)
	}

	return bills, rows.Err()
}

func (r *BillRepository) UpdateBillStatus(ctx context.Context, billID int64, status models.BillStatus) error {
	query := `
		UPDATE bills
		SET status = $1, closed_at = $2
		WHERE id = $3
	`

	var closedAt *time.Time
	if status == models.BillStatusClosed {
		now := time.Now()
		closedAt = &now
	}

	_, err := r.db.ExecContext(ctx, query, status, closedAt, billID)
	return err
}

func (r *BillRepository) UpdateBillTotalAmount(ctx context.Context, billID int64, totalAmount float64) error {
	query := `
		UPDATE bills
		SET total_amount = $1
		WHERE id = $2
	`

	_, err := r.db.ExecContext(ctx, query, totalAmount, billID)
	return err
}

func (r *BillRepository) CreateLineItem(ctx context.Context, params models.CreateLineItemParams) (*models.LineItem, error) {
	query := `
		INSERT INTO line_items (bill_id, amount, currency, quantity, unit_price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, bill_id, amount, currency, quantity, unit_price, created_at
	`

	var lineItem models.LineItem
	err := r.db.QueryRowContext(
		ctx,
		query,
		params.BillID,
		params.Amount,
		params.Currency,
		params.Quantity,
		params.UnitPrice,
	).Scan(
		&lineItem.ID,
		&lineItem.BillID,
		&lineItem.Amount,
		&lineItem.Currency,
		&lineItem.Quantity,
		&lineItem.UnitPrice,
		&lineItem.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &lineItem, nil
}

func (r *BillRepository) GetLineItemsByBillID(ctx context.Context, billID int64) ([]*models.LineItem, error) {
	query := `
		SELECT id, bill_id, amount, currency, quantity, unit_price, created_at
		FROM line_items
		WHERE bill_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lineItems []*models.LineItem
	for rows.Next() {
		var item models.LineItem
		err := rows.Scan(
			&item.ID,
			&item.BillID,
			&item.Amount,
			&item.Currency,
			&item.Quantity,
			&item.UnitPrice,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		lineItems = append(lineItems, &item)
	}

	return lineItems, rows.Err()
}

func (r *BillRepository) DeleteLineItem(ctx context.Context, lineItemID int64) error {
	query := `DELETE FROM line_items WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, lineItemID)
	return err
}

func (r *BillRepository) GetOpenBillsForCustomer(ctx context.Context, customerID string) ([]*models.Bill, error) {
	query := `
		SELECT id, customer_id, currency, status, total_amount, billing_period_start,
		       billing_period_end, closed_at, created_at
		FROM bills
		WHERE customer_id = $1 AND status = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, customerID, models.BillStatusOpen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bills []*models.Bill
	for rows.Next() {
		var bill models.Bill
		err := rows.Scan(
			&bill.ID,
			&bill.CustomerID,
			&bill.Currency,
			&bill.Status,
			&bill.TotalAmount,
			&bill.BillingPeriodStart,
			&bill.BillingPeriodEnd,
			&bill.ClosedAt,
			&bill.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		bills = append(bills, &bill)
	}

	return bills, rows.Err()
}

func (r *BillRepository) GetBillsByStatus(ctx context.Context, status models.BillStatus) ([]*models.Bill, error) {
	query := `
		SELECT id, customer_id, currency, status, total_amount, billing_period_start,
		       billing_period_end, closed_at, created_at
		FROM bills
		WHERE LOWER(status) = LOWER($1)
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bills []*models.Bill
	for rows.Next() {
		var bill models.Bill
		err := rows.Scan(
			&bill.ID,
			&bill.CustomerID,
			&bill.Currency,
			&bill.Status,
			&bill.TotalAmount,
			&bill.BillingPeriodStart,
			&bill.BillingPeriodEnd,
			&bill.ClosedAt,
			&bill.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		bills = append(bills, &bill)
	}

	return bills, rows.Err()
}
