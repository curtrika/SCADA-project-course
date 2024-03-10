package service

import (
	"errors"
	"io"
	"time"

	"context"
	"fmt"
	"log"
	"service/internal/OPC"
	"service/internal/config"
	"service/internal/models"

	"github.com/AlexandrLevkovets/opcua"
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

	readRequest := &ua.ReadRequest{
		MaxAge: 2000,
		NodesToRead: []*ua.ReadValueID{
			{NodeID: id},
		},
		TimestampsToReturn: ua.TimestampsToReturnBoth,
	}

	var readResponsible *ua.ReadResponse
	for {
		readResponsible, err = client.Read(ctx, readRequest)
		if err == nil {
			break
		}

		// Following switch contains known errors that can be retried by the user.
		// Best practice is to do it on read operations.
		switch {
		case err == io.EOF && client.State() != opcua.Closed:
			// has to be retried unless user closed the connection
			time.After(1 * time.Second)
			continue

		case errors.Is(err, ua.StatusBadSessionIDInvalid):
			// Session is not activated has to be retried. Session will be recreated internally.
			time.After(1 * time.Second)
			continue

		case errors.Is(err, ua.StatusBadSessionNotActivated):
			// Session is invalid has to be retried. Session will be recreated internally.
			time.After(1 * time.Second)
			continue

		case errors.Is(err, ua.StatusBadSecureChannelIDInvalid):
			// secure channel will be recreated internally.
			time.After(1 * time.Second)
			continue

		default:
			log.Fatalf("Read failed: %s", err)
		}
	}

	if readResponsible != nil && readResponsible.Results[0].Status != ua.StatusOK {
		log.Fatalf("Status not OK: %v", readResponsible.Results[0].Status)
	}

	currentValue := readResponsible.Results[0].Value.Value()
	log.Printf("Current value: %v", currentValue)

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
