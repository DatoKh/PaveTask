package billingwf

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func AutoCloseBillWorkflow(ctx workflow.Context, input AutoCloseBillInput) error {
	now := workflow.Now(ctx)
	if input.EndsAt.After(now) {
		delay := input.EndsAt.Sub(now)
		if err := workflow.Sleep(ctx, delay); err != nil {
			return err
		}
	}

	opts := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    10,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, opts)

	return workflow.ExecuteActivity(ctx, CloseBillActivity, input.BillID).Get(ctx, nil)
}
