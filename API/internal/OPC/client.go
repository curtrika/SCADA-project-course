package OPC

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/ua"
)

func SetupOPCUAConnection(endpoint string) (client *opcua.Client, error error) {
	fullEndpoint := "opc.tcp://" + endpoint
	ctx := context.Background()
	allEndpoints, err := opcua.GetEndpoints(ctx, fullEndpoint)
	if err != nil {
		return nil, err
	}
	ep := opcua.SelectEndpoint(allEndpoints, "", ua.MessageSecurityModeFromString("None"))
	if ep == nil {
		return nil, err
	}
	ep.EndpointURL = fullEndpoint

	fmt.Println("*", ep.SecurityPolicyURI, ep.SecurityMode)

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
		return nil, err
	}
	if err := client.Connect(ctx); err != nil {
		return nil, err
	}
	return client, nil
}
