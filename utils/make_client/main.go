package make_client

import (
	"context"
	"github.com/gopcua/opcua"
	"log"
)

func GetClient(endpoint string) (client *opcua.Client, error error) {
	fullEndpoint := "opc.tcp://" + endpoint
	ctx := context.Background()
	client, err := opcua.NewClient(fullEndpoint)
	if err != nil {
		return nil, err
	}
	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
		return nil, err
	}
	return client, nil
}
