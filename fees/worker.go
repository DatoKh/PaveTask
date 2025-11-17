package fees

import (
	"log"

	"encore.app/billingwf"
	"encore.app/fees/repository"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func init() {
	billingwf.BillRepo = repository.NewBillRepository(db.Stdlib())

	go startTemporalWorker()
}

func startTemporalWorker() {
	c, err := client.Dial(client.Options{
		HostPort: client.DefaultHostPort,
	})
	if err != nil {
		log.Printf("temporal worker: unable to create client: %v", err)
		return
	}

	w := worker.New(c, "billing-task-queue", worker.Options{})
	w.RegisterWorkflow(billingwf.AutoCloseBillWorkflow)
	w.RegisterActivity(billingwf.CloseBillActivity)

	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Printf("temporal worker: failed to run: %v", err)
	}
}
