package utils

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
	"publisher_to_tarantool/models"
)

func CloseClient(ctx context.Context, client *opcua.Client) error {
	err := client.Close(ctx)
	if err != nil {
		return fmt.Errorf("ошибка при закрытии клиента: %w", err)
	}
	return nil
}

func GetClient(opts models.OpcUaClientFullConfig) (client *opcua.Client, error error) {
	fullEndpoint := "opc.tcp://" + opts.Endpoint
	ctx := context.Background()
	allEndpoints, err := opcua.GetEndpoints(ctx, fullEndpoint)
	if err != nil {
		return nil, err
	}
	ep := opcua.SelectEndpoint(allEndpoints, opts.Policy, ua.MessageSecurityModeFromString(opts.Mode))
	if ep == nil {
		return nil, err
	}
	ep.EndpointURL = fullEndpoint

	fmt.Println("*", ep.SecurityPolicyURI, ep.SecurityMode)

	options := []opcua.Option{
		opcua.SecurityPolicy(opts.Policy),
		opcua.SecurityModeString(opts.Mode),
		opcua.CertificateFile(opts.CertFile),
		opcua.PrivateKeyFile(opts.KeyFile),
		opcua.AuthAnonymous(),
		opcua.SecurityFromEndpoint(ep, ua.UserTokenTypeAnonymous),
	}

	client, err = opcua.NewClient(ep.EndpointURL, options...)
	if err != nil {
		return nil, err
	}
	if err := client.Connect(ctx); err != nil {
		return nil, err
	}
	return client, nil
}
