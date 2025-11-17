package temporalclient

import (
	"log"

	"go.temporal.io/sdk/client"
)

var Client client.Client

func Init() {
	c, err := client.Dial(client.Options{
		HostPort: client.DefaultHostPort,
	})
	if err != nil {
		log.Fatalf("unable to create Temporal client: %v", err)
	}
	Client = c
}

func Close() {
	if Client != nil {
		Client.Close()
	}
}
