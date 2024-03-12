package service

import (
	"context"
	"fmt"
	"log"
	"service/internal/OPC"
	"service/internal/config"
	"service/internal/models"

	"github.com/AlexandrLevkovets/opcua/ua"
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

	newValue, err := ua.NewVariant(request.NewValue)
	if err != nil {
		log.Panicf("Invalid value: %v", err)
	}

	log.Printf("got client: %v, node: %v, val: %v", client, id, newValue)
	writeRequest := &ua.WriteRequest{
		NodesToWrite: []*ua.WriteValue{
			{
				NodeID:      id,
				AttributeID: ua.AttributeIDValue,
				Value: &ua.DataValue{
					EncodingMask: ua.DataValueValue,
					Value:        newValue,
				},
			},
		},
	}

	writeResponsible, err := client.Write(ctx, writeRequest)
	if err != nil {
		log.Fatalf("Write failed: %s", err)
	}
	log.Printf("%v", writeResponsible.Results[0])

	return "OK"
}
