package OPC

import (
	"context"
	"errors"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
)

func CloseClient(ctx context.Context, client *opcua.Client) error {
	err := client.Close(ctx)
	if err != nil {
		return fmt.Errorf("can't close client, err: %w", err)
	}
	return nil
}

func SetupOPCUAConnection(endpoint string) (client *opcua.Client, error error) {
	fullEndpoint := "opc.tcp://" + endpoint
	ctx := context.Background()
	allEndpoints, err := opcua.GetEndpoints(ctx, fullEndpoint)
	if err != nil {
		return nil, err
	}
	ep := opcua.SelectEndpoint(allEndpoints, "None", ua.MessageSecurityModeFromString("None"))
	if ep == nil {
		return nil, errors.New("can't find endpoint")
	}
	ep.EndpointURL = fullEndpoint

	options := []opcua.Option{
		opcua.SecurityPolicy("None"),
		opcua.SecurityModeString("None"),
		opcua.CertificateFile(""),
		opcua.PrivateKeyFile(""),
		opcua.AuthAnonymous(),
		opcua.SecurityFromEndpoint(ep, ua.UserTokenTypeAnonymous),
	}
	client, err = opcua.NewClient(ep.EndpointURL, options...)
	if err != nil {
		return nil, fmt.Errorf("can't initialize new OPC client, err: %w", err)
	}
	if err := client.Connect(ctx); err != nil {
		return nil, fmt.Errorf("can't setup connection, err: %w", err)
	}
	return client, nil
}
