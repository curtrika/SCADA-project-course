package service

import (
	"context"
	"fmt"
	"github.com/AlexandrLevkovets/opcua/ua"
	"log"
	"service/internal/OPC"
	"service/internal/config"
	"service/internal/models"
)

type Service interface {
	Echo(number int) string
	ChangeValue(request *models.Request) string
}

type service struct{}

func NewService(cfg config.Service) (Service, error) {
	return &service{}, nil
}

func (s *service) Echo(number int) string {
	return fmt.Sprintf("%d", number)
}

func (s *service) ChangeValue(request *models.Request) string {
	ctx := context.Background()

	log.Printf("got request, endpoint: %v, node: %v, val:%v", request.Endpoint, request.NodeID, request.NewValue)

	client, err := OPC.SetupOPCUAConnection(request.Endpoint)
	defer client.Close(ctx)

	id, err := ua.ParseNodeID(request.NodeID)
	if err != nil {
		log.Panicf("Invalid node id: %v", err)
	}

	v, err := ua.NewVariant(request.NewValue)
	if err != nil {
		log.Panicf("Invalid value: %v", err)
	}

	log.Printf("got client: %v, node: %v, val: %v", client, id, v)
	req := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      id,
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        v,
				},
			},
		},
	}

	resp, err := client.Write(ctx, req)
	if err != nil {
		log.Fatalf("Write failed: %s", err)
	}
	log.Printf("%v", resp.Results[0])

	return "OK"
}
